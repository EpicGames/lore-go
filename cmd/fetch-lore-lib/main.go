// Copyright Epic Games, Inc. All Rights Reserved.
//
// This tool installs the Lore native library next to your application binary.
// It is typically invoked via "go generate". By default the library is placed
// in the current working directory (next to the file containing the
// //go:generate directive). Use -o to specify a different directory.
//
// Source priority:
//  1. If LORE_LIB_PATH is set, copy the library from that file path. This
//     matches the runtime semantic in lore_go/native (set the env var to a
//     specific .so/.dylib/.dll file and both fetch-time and runtime use it).
//  2. Otherwise download from LORE_RELEASE_BASE_URL, falling back to the
//     build-time loreReleaseBaseURL constant in version.go (set by
//     generator/generate.py from $LORE_RELEASE_BASE_URL). The URL is
//     constructed as <base>/<dirVersion>/<artifactName>. The URL and any
//     redirect must be HTTPS (unless -allow-http), and the download must match
//     the SHA-256 pinned for it in version.go (unless -allow-unverified and no
//     pin exists).
//
// How the artifact is named and retrieved is controlled by two build-time
// constants in version.go (see fetch_native_version.ji):
//   - loreArtifactNaming: "short" (liblore-<tag>-linux-x86_64.so, lore-<tag>.dll)
//     or "triple" (rust target triples, e.g. -x86_64-unknown-linux-gnu).
//   - loreArtifactFormat: "direct" (download the raw library file) or "archive"
//     (download a .tar.gz/.zip bundle and extract the library member).
//
// An "archive" build's name and branch are in its base URL (e.g. .../nightly/<name>),
// so they never alter its version.
//
// linux/arm64 has two libraries: one tuned for Graviton3+ (Neoverse V1,
// neoverse-512tvb), which dies with SIGILL on older Arm CPUs, and a generic one.
// -linux-arm64-build (default $LORE_LINUX_ARM64_BUILD, then "auto") picks
// between them; see resolveLinuxArm64Build.

package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type platformInfo struct {
	artifactName string // remote filename to download, e.g. liblore-v0.8.1-macos-arm64.dylib
	localName    string // platform default name, e.g. liblore.dylib
	archiveKind  string // "tar.gz", "zip", or "" for a direct (unbundled) download
	member       string // when archived, the file within the archive to extract
}

// sanitizeBranch normalizes a branch name for use in a release path component:
// '/' and any char outside [A-Za-z0-9._-] become '-', then runs of '-' collapse.
func sanitizeBranch(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	out := b.String()
	for strings.Contains(out, "--") {
		out = strings.ReplaceAll(out, "--", "-")
	}
	return out
}

// buildConfig is the set of build-time values baked into version.go that
// determine which artifact the fetcher retrieves and from where. Captured as a
// struct so the resolution logic is unit-testable independent of the consts.
type buildConfig struct {
	version         string
	revision        string
	siblingRevision string
	name            string
	branch          string
	siblingBranch   string
	format          string // "direct" | "archive"
	naming          string // "short" | "triple"
	// Chosen at fetch time, not baked: linuxArm64Graviton or linuxArm64Generic.
	// Empty means Graviton.
	linuxArm64Build string
}

const (
	linuxArm64Auto     = "auto"
	linuxArm64Graviton = "graviton"
	linuxArm64Generic  = "generic"
)

// gravitonFeatures are the /proc/cpuinfo flags for the extensions the
// neoverse-512tvb target enables; CPUs lacking any of them cannot run the
// Graviton library.
var gravitonFeatures = []string{"sve", "bf16", "i8mm"}

func cpuinfoHasGravitonFeatures(cpuinfo string) bool {
	for _, line := range strings.Split(cpuinfo, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(key) != "Features" {
			continue
		}
		have := make(map[string]bool)
		for _, f := range strings.Fields(value) {
			have[f] = true
		}
		for _, f := range gravitonFeatures {
			if !have[f] {
				return false
			}
		}
		return true
	}
	return false
}

// resolveLinuxArm64Build maps the requested build to linuxArm64Graviton or
// linuxArm64Generic. It returns "" for targets other than linux/arm64.
//
// "auto" inspects the CPU only when fetching for this host, since the library
// is meant to run here. For any other target the build machine says nothing
// about the deployment machine, so auto picks the generic library, which runs
// on every arm64 CPU. Only the archive layout publishes a generic library;
// direct layouts predate it, so auto keeps Graviton there.
func resolveLinuxArm64Build(requested, format, targetOS, targetArch, hostOS, hostArch string, readCPUInfo func() (string, error)) (build, reason string, err error) {
	if targetOS != "linux" || targetArch != "arm64" {
		return "", "", nil
	}
	switch requested {
	case linuxArm64Graviton:
		return linuxArm64Graviton, "requested", nil
	case linuxArm64Generic:
		if format != "archive" {
			return "", "", fmt.Errorf("the generic linux/arm64 library is only published as an archive build; this SDK fetches %q builds", format)
		}
		return linuxArm64Generic, "requested", nil
	case "", linuxArm64Auto:
	default:
		return "", "", fmt.Errorf("unknown linux/arm64 build %q (want %s, %s or %s)", requested, linuxArm64Auto, linuxArm64Generic, linuxArm64Graviton)
	}

	if format != "archive" {
		return linuxArm64Graviton, "auto: only build in the direct layout", nil
	}
	if hostOS != targetOS || hostArch != targetArch {
		return linuxArm64Generic, "auto: fetching for another machine", nil
	}
	cpuinfo, err := readCPUInfo()
	if err != nil {
		return linuxArm64Generic, fmt.Sprintf("auto: cannot read CPU features (%v)", err), nil
	}
	if cpuinfoHasGravitonFeatures(cpuinfo) {
		return linuxArm64Graviton, "auto: CPU supports " + strings.Join(gravitonFeatures, "/"), nil
	}
	return linuxArm64Generic, "auto: CPU lacks " + strings.Join(gravitonFeatures, "/"), nil
}

func bakedConfig() buildConfig {
	return buildConfig{
		version:         loreVersion,
		revision:        loreRevision,
		siblingRevision: loreSiblingRevision,
		name:            loreName,
		branch:          loreBranch,
		siblingBranch:   loreSiblingBranch,
		format:          loreArtifactFormat,
		naming:          loreArtifactNaming,
	}
}

// fileVersion returns the version embedded in artifact filenames, matching the
// layout the release pipeline uses when it uploads them:
//
//	stable release            -> vX.Y.Z
//	prerelease (composite)    -> vX.Y.Z-<sibling>_<primary>
//	prerelease with name      -> vX.Y.Z-<sibling>_<primary>-NAME  (direct only;
//	                             an archive build's name is in its base URL)
//
// version is baked from the full, un-normalized build version (e.g.
// "0.8.2-nightly"); a leading 'v' is added if missing.
func (c buildConfig) fileVersion() string {
	version := c.version
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}

	revision := c.revision
	if c.siblingRevision != "" {
		revision = c.siblingRevision + "_" + c.revision
	}

	fileVersion := version
	if revision != "" {
		fileVersion += "-" + revision
	}
	if c.name != "" && c.format != "archive" {
		fileVersion += "-" + c.name
	}
	return fileVersion
}

// dirVersion returns the directory component of the artifact URL. For feature
// prerelease builds (no name, and a non-'main' primary or sibling branch) the
// release pipeline disambiguates the directory with a branch suffix
// ("-lore_<sibling-branch>__urc_<primary-branch>"); otherwise it equals the
// file version. Stable releases live directly under the version tag, so this
// returns fileVersion for them too, as does the archive layout, whose folder is
// always the file version.
func (c buildConfig) dirVersion() string {
	fileVersion := c.fileVersion()
	if c.name != "" || c.format == "archive" {
		return fileVersion
	}
	primary := c.branch
	if primary == "" {
		primary = "main"
	}
	overlay := c.siblingBranch
	if overlay == "" {
		overlay = "main"
	}
	if primary != "main" || overlay != "main" {
		return fmt.Sprintf("%s-lore_%s__urc_%s",
			fileVersion, sanitizeBranch(overlay), sanitizeBranch(primary))
	}
	return fileVersion
}

// platformTokens returns, for the running platform, the library's local name,
// raw file extension, the "short" platform token, the rust target triple, and
// the archive extension used when the lib is bundled.
func platformTokens(goos, goarch string) (localName, rawExt, short, triple, archiveExt string, err error) {
	switch {
	case goos == "windows" && goarch == "amd64":
		// Windows short names carry no platform token (lore-<tag>.dll).
		return "lore.dll", "dll", "", "x86_64-pc-windows-msvc", "zip", nil
	case goos == "darwin" && goarch == "arm64":
		return "liblore.dylib", "dylib", "macos-arm64", "aarch64-apple-darwin", "tar.gz", nil
	case goos == "linux" && goarch == "arm64":
		return "liblore.so", "so", "linux-arm64", "aarch64-unknown-linux-gnu-neoverse-512tvb", "tar.gz", nil
	case goos == "linux" && goarch == "amd64":
		return "liblore.so", "so", "linux-x86_64", "x86_64-unknown-linux-gnu", "tar.gz", nil
	default:
		return "", "", "", "", "", fmt.Errorf("unsupported platform: %s/%s", goos, goarch)
	}
}

func (c buildConfig) resolvePlatform(goos, goarch string) (*platformInfo, error) {
	localName, rawExt, short, triple, archiveExt, err := platformTokens(goos, goarch)
	if err != nil {
		return nil, err
	}
	if goos == "linux" && goarch == "arm64" && c.linuxArm64Build == linuxArm64Generic {
		triple = "aarch64-unknown-linux-gnu"
	}
	fileVersion := c.fileVersion()

	// Archive distribution (e.g. open-source releases): a triple-named bundle
	// (always 'liblore-' prefixed, even on Windows) whose payload is the
	// generically-named library.
	if c.format == "archive" {
		return &platformInfo{
			artifactName: fmt.Sprintf("liblore-%s-%s.%s", fileVersion, triple, archiveExt),
			localName:    localName,
			archiveKind:  archiveExt,
			member:       localName,
		}, nil
	}

	// Direct distribution: a single raw library file. The Windows DLL uses the
	// 'lore-' prefix; the Unix shared libs use 'liblore-'.
	token := short
	if c.naming == "triple" {
		token = triple
	}
	var artifactName string
	if goos == "windows" {
		if token == "" {
			artifactName = fmt.Sprintf("lore-%s.%s", fileVersion, rawExt)
		} else {
			artifactName = fmt.Sprintf("lore-%s-%s.%s", fileVersion, token, rawExt)
		}
	} else {
		artifactName = fmt.Sprintf("liblore-%s-%s.%s", fileVersion, token, rawExt)
	}
	return &platformInfo{artifactName: artifactName, localName: localName}, nil
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source: %w", err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}
	defer out.Close()
	written, err := io.Copy(out, in)
	if err != nil {
		return fmt.Errorf("failed to copy: %w", err)
	}
	fmt.Printf("  Copied %d bytes\n", written)
	return nil
}

// errInsecureURL reports a download URL or redirect target that is not HTTPS
// while plain HTTP is not allowed.
var errInsecureURL = errors.New("refusing a URL that is not HTTPS")

// checkScheme accepts an HTTPS URL, and a plain HTTP one only if allowHTTP.
func checkScheme(u *url.URL, allowHTTP bool) error {
	if u.Scheme == "https" || (u.Scheme == "http" && allowHTTP) {
		return nil
	}
	return fmt.Errorf("%w: %s://%s", errInsecureURL, u.Scheme, u.Host)
}

// newFetcher returns a fetcher over transport (nil for the default) that
// applies checkScheme to every URL and redirect target.
func newFetcher(transport http.RoundTripper, allowHTTP bool) fetcher {
	return fetcher{
		client: &http.Client{
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("stopped after 10 redirects")
				}
				return checkScheme(req.URL, allowHTTP)
			},
		},
		allowHTTP: allowHTTP,
	}
}

// errUnpinned reports a download for which the SDK holds no SHA-256 while
// unverified downloads are not allowed.
var errUnpinned = errors.New("no SHA-256 pinned for the artifact")

// errChecksumMismatch reports a download whose SHA-256 differs from its pin.
var errChecksumMismatch = errors.New("SHA-256 mismatch")

// checkDigest compares the hex SHA-256 got against the pin want.
func checkDigest(name, got, want string) error {
	if got != want {
		return fmt.Errorf("%w: %s has %s, want %s", errChecksumMismatch, name, got, want)
	}
	return nil
}

// fileSHA256 returns the hex SHA-256 of the file at path.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// fetcher downloads release files.
type fetcher struct {
	client    *http.Client
	allowHTTP bool
}

// download writes the body at rawURL to destPath and returns its hex SHA-256.
func (f *fetcher) download(rawURL, destPath string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if err := checkScheme(u, f.allowHTTP); err != nil {
		return "", err
	}
	resp, err := f.client.Get(rawURL)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}

	h := sha256.New()
	written, err := io.Copy(io.MultiWriter(out, h), resp.Body)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("  Written %d bytes\n", written)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// downloadVerified downloads rawURL to a new temp file in dir (the system temp
// directory if empty) and checks it against the pin want, if any. It returns
// the temp file's path, which the caller removes; on error nothing is left.
func (f *fetcher) downloadVerified(rawURL, dir, pattern, want string) (string, error) {
	tmp, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	tmp.Close()
	got, err := f.download(rawURL, tmp.Name())
	if err == nil && want != "" {
		err = checkDigest(rawURL, got, want)
	}
	if err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

// extractMembers writes each wanted member (matched by base name) to its
// destination in one pass, since a tar.gz can only be read front to back. It
// returns the members it found. Supports gzipped tar and zip.
func extractMembers(archivePath, kind string, dests map[string]string) (map[string]bool, error) {
	found := make(map[string]bool, len(dests))
	var err error
	switch kind {
	case "tar.gz":
		err = extractTarGz(archivePath, dests, found)
	case "zip":
		err = extractZip(archivePath, dests, found)
	default:
		err = fmt.Errorf("unsupported archive kind: %s", kind)
	}
	return found, err
}

func extractTarGz(archivePath string, dests map[string]string, found map[string]bool) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("failed to open gzip: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for len(found) < len(dests) {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to read tar: %w", err)
		}
		name := filepath.Base(hdr.Name)
		dest, ok := dests[name]
		if !ok || found[name] {
			continue
		}
		if err := writeMember(tr, name, dest); err != nil {
			return err
		}
		found[name] = true
	}
	return nil
}

func extractZip(archivePath string, dests map[string]string, found map[string]bool) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open zip: %w", err)
	}
	defer zr.Close()
	for _, zf := range zr.File {
		name := filepath.Base(zf.Name)
		dest, ok := dests[name]
		if !ok || found[name] {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return fmt.Errorf("failed to open %s: %w", name, err)
		}
		err = writeMember(rc, name, dest)
		rc.Close()
		if err != nil {
			return err
		}
		found[name] = true
	}
	return nil
}

func writeMember(r io.Reader, name, destPath string) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination: %w", err)
	}
	written, err := io.Copy(out, r) //nolint:gosec // archive verified against its pin, or allowed unverified
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(destPath)
		return fmt.Errorf("failed to extract %s: %w", name, err)
	}
	fmt.Printf("  Extracted %s (%d bytes)\n", name, written)
	return nil
}

func versionFilePath(dir string) string {
	return filepath.Join(dir, ".lore-version")
}

func checkVersion(dir, source string) bool {
	data, err := os.ReadFile(versionFilePath(dir))
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) == source
}

func writeVersion(dir, source string) error {
	return os.WriteFile(versionFilePath(dir), []byte(source+"\n"), 0o644)
}

// noExt strips the final extension from a filename (e.g. liblore.dylib ->
// liblore, liblore-v0.8.1-linux-x86_64.so -> liblore-v0.8.1-linux-x86_64).
func noExt(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// downloadOptional fetches rawURL to destPath best-effort. License files may not
// exist for every build, so a missing file (or any download error) is logged
// and ignored rather than failing the run.
func (f *fetcher) downloadOptional(rawURL, destPath string) {
	if _, err := f.download(rawURL, destPath); err != nil {
		fmt.Printf("  (optional) %s not fetched: %v\n", filepath.Base(destPath), err)
	}
}

// fetchDirectLicenses downloads the optional license files that sit next to a
// directly-distributed library in the same remote directory:
//   - Lore_Licenses.txt              (shared; name kept as-is)
//   - <remote-lib-basename>.THIRD-PARTY-NOTICES.txt, placed next to the library
//     as <local-lib-basename>.THIRD-PARTY-NOTICES.txt (e.g. liblore.THIRD-PARTY-NOTICES.txt)
//
// Both are optional — a build typically ships one or the other.
func (f *fetcher) fetchDirectLicenses(dirURL string, platform *platformInfo, outputDir string) {
	f.downloadOptional(dirURL+"/Lore_Licenses.txt", filepath.Join(outputDir, "Lore_Licenses.txt"))

	remoteNotices := noExt(platform.artifactName) + ".THIRD-PARTY-NOTICES.txt"
	localNotices := noExt(platform.localName) + ".THIRD-PARTY-NOTICES.txt"
	f.downloadOptional(dirURL+"/"+remoteNotices, filepath.Join(outputDir, localNotices))
}

// installer installs one platform's library into outputDir from libPath, a
// local file, or else from source, a release URL under dirURL. A download must
// match the pin sha256, unless allowUnverified and there is no pin.
type installer struct {
	fetcher
	platform        *platformInfo
	outputDir       string
	libPath         string
	source          string
	dirURL          string
	tempDir         string // for the downloaded archive; empty for the system default
	sha256          string
	allowUnverified bool
	fileVersion     string
	target          string // GOOS/GOARCH, for messages
}

// marker returns the content of the version marker: the source, and for a
// pinned download its pin, so that a library installed under another pin or
// none is fetched again.
func (in *installer) marker() string {
	if in.libPath == "" && in.sha256 != "" {
		return in.source + " sha256:" + in.sha256
	}
	return in.source
}

// installedOK reports whether the library at destPath may be kept: its marker
// matches and, for a pinned direct download, the file still matches the pin.
func (in *installer) installedOK(destPath string) bool {
	if !checkVersion(in.outputDir, in.marker()) {
		fmt.Printf("Lore library version mismatch or missing marker, refreshing\n")
		return false
	}
	if in.libPath == "" && in.sha256 != "" && in.platform.archiveKind == "" {
		got, err := fileSHA256(destPath)
		if err != nil || got != in.sha256 {
			fmt.Printf("Lore library does not match its SHA-256, refreshing\n")
			return false
		}
	}
	return true
}

// placeFile installs the temp file tmp as dest with mode 0644; on error it
// removes tmp.
func placeFile(tmp, dest string) error {
	err := os.Chmod(tmp, 0o644)
	if err == nil {
		err = os.Rename(tmp, dest)
	}
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("failed to install library: %w", err)
	}
	return nil
}

func (in *installer) install() error {
	destPath := filepath.Join(in.outputDir, in.platform.localName)

	if in.libPath == "" && in.sha256 == "" {
		if !in.allowUnverified {
			return fmt.Errorf("%w %s; generate the SDK with a pin for it in $LORE_ARTIFACT_SHA256SUMS, or pass -allow-unverified", errUnpinned, in.platform.artifactName)
		}
		fmt.Printf("Warning: no SHA-256 pinned for %s; installing it unverified\n", in.platform.artifactName)
	}

	// The marker records the source and pin rather than the version: builds
	// from different branches or names can share a version.
	if _, err := os.Stat(destPath); err == nil {
		if in.installedOK(destPath) {
			fmt.Printf("Lore library %s already present at %s\n", in.fileVersion, destPath)
			return nil
		}
		os.Remove(destPath)
	}
	os.Remove(versionFilePath(in.outputDir))

	if in.libPath != "" {
		if _, err := os.Stat(in.libPath); err != nil {
			return fmt.Errorf("LORE_LIB_PATH=%s: %w", in.libPath, err)
		}
		fmt.Printf("Copying Lore library from %s to %s\n", in.libPath, destPath)
		if err := copyFile(in.libPath, destPath); err != nil {
			return fmt.Errorf("copy failed: %w", err)
		}
	} else {
		fmt.Printf("Downloading Lore %s for %s...\n", in.fileVersion, in.target)
		fmt.Printf("  URL: %s\n", in.source)
		fmt.Printf("  Destination: %s\n", destPath)
		if err := os.MkdirAll(in.outputDir, 0o755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}

		if in.platform.archiveKind == "" {
			tmp, err := in.downloadVerified(in.source, in.outputDir, ".lore-lib-*", in.sha256)
			if err != nil {
				return fmt.Errorf("download failed: %w", err)
			}
			if err := placeFile(tmp, destPath); err != nil {
				return err
			}
			// License files ship as separate files alongside the library.
			in.fetchDirectLicenses(in.dirURL, in.platform, in.outputDir)
		} else {
			tmp, err := in.downloadVerified(in.source, in.tempDir, "lore-lib-*."+in.platform.archiveKind, in.sha256)
			if err != nil {
				return fmt.Errorf("download failed: %w", err)
			}
			defer os.Remove(tmp)
			// The library is extracted to a temp file and placed only once
			// extraction succeeds.
			lib, err := os.CreateTemp(in.outputDir, ".lore-lib-*")
			if err != nil {
				return fmt.Errorf("failed to create temp file: %w", err)
			}
			lib.Close()
			defer os.Remove(lib.Name())
			// License files are bundled inside the release archive: LICENSE.txt
			// and THIRD-PARTY-NOTICES.txt in an open-source build,
			// Lore_Licenses.txt in a private one.
			dests := map[string]string{in.platform.member: lib.Name()}
			for _, name := range []string{"LICENSE.txt", "Lore_Licenses.txt", "THIRD-PARTY-NOTICES.txt"} {
				dests[name] = filepath.Join(in.outputDir, name)
			}
			found, err := extractMembers(tmp, in.platform.archiveKind, dests)
			if err == nil && !found[in.platform.member] {
				err = fmt.Errorf("member %s not found in archive", in.platform.member)
			}
			if err != nil {
				err = fmt.Errorf("extract failed: %w", err)
			} else {
				err = placeFile(lib.Name(), destPath)
			}
			if err != nil {
				for name := range found {
					os.Remove(dests[name])
				}
				return err
			}
		}
	}

	if err := writeVersion(in.outputDir, in.marker()); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to write version marker: %v\n", err)
	}
	return nil
}

func main() {
	outputDir := flag.String("o", ".", "output directory for the native library")
	targetOS := flag.String("os", runtime.GOOS, "target OS (e.g. linux, darwin, windows)")
	targetArch := flag.String("arch", runtime.GOARCH, "target architecture (e.g. amd64, arm64)")
	defaultArm64Build := os.Getenv("LORE_LINUX_ARM64_BUILD")
	if defaultArm64Build == "" {
		defaultArm64Build = linuxArm64Auto
	}
	arm64Build := flag.String("linux-arm64-build", defaultArm64Build,
		"linux/arm64 library: auto, generic (any arm64 CPU) or graviton (Graviton3+/Neoverse V1+ only)")
	allowHTTP := flag.Bool("allow-http", os.Getenv("LORE_ALLOW_HTTP") == "1",
		"allow plain HTTP downloads and redirects, for a local or test source (default $LORE_ALLOW_HTTP=1)")
	allowUnverified := flag.Bool("allow-unverified", os.Getenv("LORE_ALLOW_UNVERIFIED") == "1",
		"install a download for which the SDK pins no SHA-256 (default $LORE_ALLOW_UNVERIFIED=1)")
	flag.Parse()

	cfg := bakedConfig()
	fileVersion := cfg.fileVersion()

	libPath := os.Getenv("LORE_LIB_PATH")
	if libPath == "" {
		build, reason, err := resolveLinuxArm64Build(*arm64Build, cfg.format, *targetOS, *targetArch,
			runtime.GOOS, runtime.GOARCH, func() (string, error) {
				data, err := os.ReadFile("/proc/cpuinfo")
				return string(data), err
			})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if build != "" {
			fmt.Printf("Using the %s linux/arm64 library (%s)\n", build, reason)
		}
		cfg.linuxArm64Build = build
	}

	platform, err := cfg.resolvePlatform(*targetOS, *targetArch)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	in := &installer{
		fetcher:         newFetcher(nil, *allowHTTP),
		platform:        platform,
		outputDir:       *outputDir,
		libPath:         libPath,
		source:          libPath,
		sha256:          loreArtifactSHA256[platform.artifactName],
		allowUnverified: *allowUnverified,
		fileVersion:     fileVersion,
		target:          *targetOS + "/" + *targetArch,
	}
	if libPath == "" {
		baseURL := os.Getenv("LORE_RELEASE_BASE_URL")
		if baseURL == "" {
			baseURL = loreReleaseBaseURL
		}
		if baseURL == "" {
			fmt.Fprintln(os.Stderr,
				"Error: no Lore release base URL configured. Set LORE_RELEASE_BASE_URL or rebuild the SDK with $LORE_RELEASE_BASE_URL set.")
			os.Exit(1)
		}
		in.dirURL = fmt.Sprintf("%s/%s", strings.TrimRight(baseURL, "/"), cfg.dirVersion())
		in.source = fmt.Sprintf("%s/%s", in.dirURL, platform.artifactName)
		if *allowHTTP {
			fmt.Println("Warning: plain HTTP is allowed; the download is not protected in transit")
		}
	}

	if err := in.install(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Successfully obtained Lore library %s\n", fileVersion)
}
