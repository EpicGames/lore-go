// Copyright Epic Games, Inc. All Rights Reserved.

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// testLib is incompressible, so a truncated test archive ends inside it.
var testLib = func() string {
	b := make([]byte, 64<<10)
	rand.New(rand.NewSource(1)).Read(b)
	return string(b)
}()

// testArchive returns a tar.gz holding LICENSE.txt, then liblore.so.
func testArchive(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for _, m := range []struct{ name, body string }{{"LICENSE.txt", "license"}, {"liblore.so", testLib}} {
		if err := tw.WriteHeader(&tar.Header{Name: m.name, Mode: 0o644, Size: int64(len(m.body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(m.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// testInstaller returns an installer for the linux/amd64 build of v0.8.1 in
// format ("archive" or "direct") under baseURL, pinned to pin and writing to
// fresh output and temp directories.
func testInstaller(t *testing.T, client *http.Client, allowHTTP bool, baseURL, format, pin string) *installer {
	t.Helper()
	cfg := buildConfig{version: "v0.8.1", format: format, naming: "triple"}
	platform, err := cfg.resolvePlatform("linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	dirURL := baseURL + "/" + cfg.dirVersion()
	return &installer{
		fetcher:     newFetcher(client.Transport, allowHTTP),
		platform:    platform,
		outputDir:   filepath.Join(t.TempDir(), "out"),
		tempDir:     t.TempDir(),
		source:      dirURL + "/" + platform.artifactName,
		dirURL:      dirURL,
		sha256:      pin,
		fileVersion: cfg.fileVersion(),
		target:      "linux/amd64",
	}
}

// bodyHandler serves body at every path and counts the requests in hits,
// if not nil.
func bodyHandler(body []byte, hits ...*int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, h := range hits {
			*h++
		}
		_, _ = w.Write(body)
	})
}

func assertInstalled(t *testing.T, in *installer) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(in.outputDir, "liblore.so"))
	if err != nil || string(got) != testLib {
		t.Errorf("library has %d bytes (err %v), want the %d test bytes", len(got), err, len(testLib))
	}
	if fi, err := os.Stat(filepath.Join(in.outputDir, "liblore.so")); err == nil && runtime.GOOS != "windows" && fi.Mode().Perm() != 0o644 {
		t.Errorf("library mode = %v, want 0644", fi.Mode().Perm())
	}
	if !checkVersion(in.outputDir, in.marker()) {
		t.Error("version marker not written")
	}
}

// assertNotInstalled checks that the output and temp directories are empty or
// absent.
func assertNotInstalled(t *testing.T, in *installer) {
	t.Helper()
	for _, dir := range []string{in.outputDir, in.tempDir} {
		entries, err := os.ReadDir(dir)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || len(entries) != 0 {
			t.Errorf("%s holds %v (err %v) after a refused install", dir, entries, err)
		}
	}
}

func TestInstallHTTPS(t *testing.T) {
	archive := testArchive(t)
	srv := httptest.NewTLSServer(bodyHandler(archive))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), false, srv.URL, "archive", sha256Hex(archive))
	if err := in.install(); err != nil {
		t.Fatal(err)
	}
	assertInstalled(t, in)
}

func TestInstallRefusesHTTP(t *testing.T) {
	archive := testArchive(t)
	srv := httptest.NewServer(bodyHandler(archive))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), false, srv.URL, "archive", sha256Hex(archive))
	if err := in.install(); !errors.Is(err, errInsecureURL) {
		t.Fatalf("install() = %v, want errInsecureURL", err)
	}
	assertNotInstalled(t, in)
}

func TestInstallRefusesRedirectToHTTP(t *testing.T) {
	archive := testArchive(t)
	plainHits := 0
	plain := httptest.NewServer(bodyHandler(archive, &plainHits))
	defer plain.Close()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+r.URL.Path, http.StatusFound)
	}))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), false, srv.URL, "archive", sha256Hex(archive))
	if err := in.install(); !errors.Is(err, errInsecureURL) {
		t.Fatalf("install() = %v, want errInsecureURL", err)
	}
	if plainHits != 0 {
		t.Errorf("%d requests to the HTTP server, want none", plainHits)
	}
	assertNotInstalled(t, in)

	in = testInstaller(t, srv.Client(), true, srv.URL, "archive", sha256Hex(archive))
	if err := in.install(); err != nil {
		t.Fatalf("install() with allowHTTP = %v", err)
	}
	assertInstalled(t, in)
}

func TestInstallAllowHTTP(t *testing.T) {
	archive := testArchive(t)
	srv := httptest.NewServer(bodyHandler(archive))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), true, srv.URL, "archive", sha256Hex(archive))
	if err := in.install(); err != nil {
		t.Fatal(err)
	}
	assertInstalled(t, in)
}

func TestCheckScheme(t *testing.T) {
	for _, tc := range []struct {
		url       string
		allowHTTP bool
		ok        bool
	}{
		{"https://example.com/a", false, true},
		{"http://example.com/a", false, false},
		{"http://example.com/a", true, true},
		{"ftp://example.com/a", true, false},
		{"file:///tmp/a", true, false},
	} {
		u, err := url.Parse(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		err = checkScheme(u, tc.allowHTTP)
		if insecure := errors.Is(err, errInsecureURL); insecure == tc.ok {
			t.Errorf("%s (allowHTTP=%v): err = %v, want refused=%v", tc.url, tc.allowHTTP, err, !tc.ok)
		}
	}
}

func TestInstallRefusesChecksumMismatch(t *testing.T) {
	archive := testArchive(t)
	for _, tc := range []struct{ format, pin string }{
		{"archive", sha256Hex(archive)},
		{"direct", sha256Hex([]byte(testLib))},
	} {
		t.Run(tc.format, func(t *testing.T) {
			// Not a valid archive: an extraction error would mean the hash
			// was not checked first.
			tampered := []byte("not an archive")
			if tc.format == "direct" {
				tampered = []byte(testLib + "!")
			}
			srv := httptest.NewTLSServer(bodyHandler(tampered))
			defer srv.Close()
			// A pin is enforced whether or not unverified downloads are allowed.
			for _, allowUnverified := range []bool{false, true} {
				in := testInstaller(t, srv.Client(), false, srv.URL, tc.format, tc.pin)
				in.allowUnverified = allowUnverified
				if err := in.install(); !errors.Is(err, errChecksumMismatch) {
					t.Fatalf("install(allowUnverified=%v) = %v, want errChecksumMismatch", allowUnverified, err)
				}
				assertNotInstalled(t, in)
			}
		})
	}
}

func TestInstallDirect(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if filepath.Ext(r.URL.Path) != ".so" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(testLib))
	}))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), false, srv.URL, "direct", sha256Hex([]byte(testLib)))
	if err := in.install(); err != nil {
		t.Fatal(err)
	}
	assertInstalled(t, in)
}

func TestInstallRefusesUnpinned(t *testing.T) {
	archive := testArchive(t)
	hits := 0
	srv := httptest.NewTLSServer(bodyHandler(archive, &hits))
	defer srv.Close()
	in := testInstaller(t, srv.Client(), false, srv.URL, "archive", "")
	if err := in.install(); !errors.Is(err, errUnpinned) {
		t.Fatalf("install() = %v, want errUnpinned", err)
	}
	if hits != 0 {
		t.Errorf("%d downloads, want none", hits)
	}
	assertNotInstalled(t, in)

	in.allowUnverified = true
	if err := in.install(); err != nil {
		t.Fatalf("install() with allowUnverified = %v", err)
	}
	assertInstalled(t, in)
}

// An installed library is kept only while its marker names the current source
// and pin and, for a direct download, the file still matches the pin.
func TestInstallMarker(t *testing.T) {
	archive := testArchive(t)
	for _, tc := range []struct {
		format, pin string
		body        []byte
	}{
		{"archive", sha256Hex(archive), archive},
		{"direct", sha256Hex([]byte(testLib)), []byte(testLib)},
	} {
		t.Run(tc.format, func(t *testing.T) {
			hits := 0
			srv := httptest.NewTLSServer(bodyHandler(tc.body, &hits))
			defer srv.Close()
			in := testInstaller(t, srv.Client(), false, srv.URL, tc.format, tc.pin)
			libPath := filepath.Join(in.outputDir, "liblore.so")
			if err := in.install(); err != nil {
				t.Fatal(err)
			}

			before := hits
			if err := in.install(); err != nil || hits != before {
				t.Errorf("rerun: err %v, %d downloads, want none", err, hits-before)
			}

			// A marker without the pin, as written before pinning.
			if err := writeVersion(in.outputDir, in.source); err != nil {
				t.Fatal(err)
			}
			before = hits
			if err := in.install(); err != nil || hits == before {
				t.Errorf("unpinned marker: err %v, no download, want one", err)
			}
			assertInstalled(t, in)

			// A marker with another pin.
			if err := writeVersion(in.outputDir, in.source+" sha256:"+sha256Hex(nil)); err != nil {
				t.Fatal(err)
			}
			before = hits
			if err := in.install(); err != nil || hits == before {
				t.Errorf("other pin in marker: err %v, no download, want one", err)
			}
			assertInstalled(t, in)

			if err := os.WriteFile(libPath, []byte("changed"), 0o644); err != nil {
				t.Fatal(err)
			}
			before = hits
			if err := in.install(); err != nil {
				t.Fatal(err)
			}
			refetched := hits != before
			if want := tc.format == "direct"; refetched != want {
				t.Errorf("changed library: refetched = %v, want %v", refetched, want)
			}
			if refetched {
				assertInstalled(t, in)
			}
		})
	}
}

// A reinstall that fails leaves neither the old library nor a marker behind,
// nor license files extracted before the failure.
func TestInstallFailedReinstall(t *testing.T) {
	archive := testArchive(t)
	served := archive
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(served)
	}))
	defer srv.Close()

	for _, tc := range []struct {
		name        string
		body        []byte
		newPin      string
		wantErr     error
		wantLicense bool
	}{
		// The pin changes and the new download does not match it, so nothing
		// is extracted.
		{"mismatch", archive, sha256Hex(nil), errChecksumMismatch, true},
		// An unpinned, allowed download that ends inside the library; any
		// extraction error is accepted.
		{"truncated", archive[:len(archive)/2], "", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			served = archive
			in := testInstaller(t, srv.Client(), false, srv.URL, "archive", sha256Hex(archive))
			if err := in.install(); err != nil {
				t.Fatal(err)
			}
			assertInstalled(t, in)

			served = tc.body
			in.sha256, in.allowUnverified = tc.newPin, tc.newPin == ""
			err := in.install()
			if err == nil || errors.Is(err, errUnpinned) || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) {
				t.Fatalf("install() = %v, want failure (%v)", err, tc.wantErr)
			}
			for name, want := range map[string]bool{"liblore.so": false, ".lore-version": false, "LICENSE.txt": tc.wantLicense} {
				_, err := os.Stat(filepath.Join(in.outputDir, name))
				if got := err == nil; got != want {
					t.Errorf("%s present = %v, want %v", name, got, want)
				}
			}
			if entries, _ := os.ReadDir(in.tempDir); len(entries) != 0 {
				t.Errorf("temp files left: %v", entries)
			}
		})
	}
}
