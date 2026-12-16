// Copyright Epic Games, Inc. All Rights Reserved.

package types

type LoreGlobalArgs struct {
	/* Repository path */
	RepositoryPath string
	/* Directory that relative paths in this call are resolved against. Set it
	when a call may be executed by another process, such as the Lore
	service, whose own working directory is unrelated to the caller's. When
	empty, relative paths resolve against the working directory of the
	process performing the call. */
	WorkingDirectory string
	/* Correlation ID */
	CorrelationId string
	/* Identity to use */
	Identity string
	/* Force the operation if possible */
	Force bool
	/* Run operation without connecting to server */
	Offline bool
	/* Use only local data */
	Local bool
	/* Use only remote data */
	Remote bool
	/* Dry run mode, only report what would have been changed and perform no changes, locally or on the remote */
	DryRun bool
	/* Number of parallel storage connections for bulk data transfer, 0 for the default of 1.
	At most 10 are opened */
	MaxConnections uint32
	/* Search limit when iterating revisions */
	SearchLimit uint32
	/* Allow matching to the nearest matching revision when a perfect match is not available */
	SearchNearest bool
	/* Prevent the automatic incremental/step GC for this operation; it otherwise runs in the background on write operations. `repository gc` always runs a full pass regardless */
	NoGc bool
	/* Use in-memory stores instead of file-backed stores. No store data is
	read from or written to the .urc/immutable/ and .urc/mutable/ directories. */
	InMemory bool
	/* Leave the local stores' background index writes until the call ends: the delayed flushes
	of their changes, and the writes of eviction passes, which still run and evict in memory.
	The call's own flushes write as they do without it. The call writes what it held back
	before it completes, whether or not it fails, and a call that otherwise succeeds fails if
	that write fails. A storage handle opened with this holds the writes back until its close,
	whose flush writes them. In a process that serves several calls, such as the Lore service,
	a store holds back the background writes of every call on it while a call or handle that
	set this is active. If the process stops meanwhile, the index loses the changes held back:
	content fetched from the remote is fetched again, and content written locally stays in the
	packfiles unindexed until compaction reclaims it. */
	NoBackgroundFlush bool
	/* Maximum number of files being processed in parallel */
	FileCountLimit uint64
	/* Maximum total size of all files being processed in parallel */
	FileSizeLimit uint64
	/* Maximum number of parallel compression tasks */
	CompressTaskLimit uint64
	/* Keep store references alive after a repository call completes to avoid
	repeated store open/close cycles for consecutive API calls in the same process.
	The stores stay locked meanwhile, so another process using them waits. With
	`LORE_STORE_RETAIN` set to `1` or `true` in the environment of the process running
	the call, the stores are kept after every call whether or not this is set,
	unlocked, and the next call reloads them only if another process changed them. */
	StoreKeepAlive bool
	/* Duration in seconds to keep store references alive, when `store_keep_alive` or
	`LORE_STORE_RETAIN` is set. 0 means use the default (10 seconds). */
	StoreKeepAliveSeconds uint64
	/* Force sync data to storage media during store flush */
	SyncData bool
	/* Cache fragment payloads fetched from remote, and those written, in the local store, as
	a repository's `[store] cache_payloads` does for every command. Without either only state
	fragments and fragments flagged for local cache priority are retained */
	Cache bool
	/* Authentication token to use instead of the one held in the secure token
	store. Authorization tokens are exchanged from it as they are needed.

	Supplying either token puts the call in external-credential mode: `identity`
	must be left empty, since it is read from the token. */
	IdentityToken string
	/* Authorization token to use instead of exchanging one with the auth
	service. If given, will not perform token exchanges.

	Supplying either token puts the call in external-credential mode: `identity`
	must be left empty, since it is read from the token. */
	AccessToken string
	/* How much an operation reports about what it cost.

	- `0` — no statistics event, and no per-fragment counters kept for one.
	- `1` — one statistics event when the operation finishes: a commit reports
	per-action file counts and the fragment, local-store and remote-store
	totals, a storage put or upload call its item counts and the same totals,
	and a push the fragments it deduplicated, copied and put.
	- `2` — also a `FragmentWrite` event per stored fragment, which describes
	the shape of what was written rather than its sums. One event per
	fragment is the cost of this level. A storage put or upload call sends
	none, so this level reports for it what level `1` does.

	A level above the highest known behaves as the highest known. */
	Stats uint32
	/* The token that cancels this call, from `lore_cancel_token_create`. With zero, or a value
	that names no token, only `lore_shutdown` cancels the call. */
	CancelToken LoreCancelToken
	/* How often an operation emits progress events, in milliseconds. Applies
	whatever `stats` is set to, statistics being reported once at the end
	rather than on an interval. Zero takes [`DEFAULT_EVENT_INTERVAL_MS`]. */
	EventIntervalMs uint64
	/* Which authentication path to take if the server advertises both its
	gRPC auth service and an OIDC issuer. */
	AuthMode LoreAuthMode
	/* Treat the remote as a trusted source, for a caller within its
	infrastructure where performance comes first: payloads fetched from it
	have only their sizes checked against their length, are never hashed,
	and are decompressed only where their content is read. A storage handle
	takes it from the globals it is opened with. Any non-zero value trusts
	the remote, so a caller zeroes the whole struct, padding included */
	TrustRemote bool
	/* Have the call's flushes write the local stores' index in place, rather than replacing each
	of its files through a temporary file, which is faster where creating files is slow. If the
	process stops or a write fails while a file is being written, the store drops every entry
	that file held, including those of revisions and branches not yet pushed. Eviction and
	compaction replace the files they write whatever it says, and it is independent of
	`sync_data`, which syncs what is written either way. Any non-zero value writes in place */
	FastFlush bool
	/* Fail at once with `LORE_ERROR_CODE_WOULD_BLOCK` where opening the instance would wait for
	another command or process using it; retry later. Once the instance is open, the call runs
	as without it. A write call also fails while an earlier write call of its process on the
	instance still flushes after completing, where that call changed the modified times the
	instance records. Any non-zero value fails rather than waits. */
	NoBlock bool
}

type LoreGlobalArgsFFI struct {
	/* Repository path */
	RepositoryPath LoreString
	/* Directory that relative paths in this call are resolved against. Set it
	when a call may be executed by another process, such as the Lore
	service, whose own working directory is unrelated to the caller's. When
	empty, relative paths resolve against the working directory of the
	process performing the call. */
	WorkingDirectory LoreString
	/* Correlation ID */
	CorrelationId LoreString
	/* Identity to use */
	Identity LoreString
	/* Force the operation if possible */
	Force uint8
	/* Run operation without connecting to server */
	Offline uint8
	/* Use only local data */
	Local uint8
	/* Use only remote data */
	Remote uint8
	/* Dry run mode, only report what would have been changed and perform no changes, locally or on the remote */
	DryRun uint8
	/* Number of parallel storage connections for bulk data transfer, 0 for the default of 1.
	At most 10 are opened */
	MaxConnections uint32
	/* Search limit when iterating revisions */
	SearchLimit uint32
	/* Allow matching to the nearest matching revision when a perfect match is not available */
	SearchNearest uint8
	/* Prevent the automatic incremental/step GC for this operation; it otherwise runs in the background on write operations. `repository gc` always runs a full pass regardless */
	NoGc uint8
	/* Use in-memory stores instead of file-backed stores. No store data is
	read from or written to the .urc/immutable/ and .urc/mutable/ directories. */
	InMemory uint8
	/* Leave the local stores' background index writes until the call ends: the delayed flushes
	of their changes, and the writes of eviction passes, which still run and evict in memory.
	The call's own flushes write as they do without it. The call writes what it held back
	before it completes, whether or not it fails, and a call that otherwise succeeds fails if
	that write fails. A storage handle opened with this holds the writes back until its close,
	whose flush writes them. In a process that serves several calls, such as the Lore service,
	a store holds back the background writes of every call on it while a call or handle that
	set this is active. If the process stops meanwhile, the index loses the changes held back:
	content fetched from the remote is fetched again, and content written locally stays in the
	packfiles unindexed until compaction reclaims it. */
	NoBackgroundFlush uint8
	/* Maximum number of files being processed in parallel */
	FileCountLimit uint64
	/* Maximum total size of all files being processed in parallel */
	FileSizeLimit uint64
	/* Maximum number of parallel compression tasks */
	CompressTaskLimit uint64
	/* Keep store references alive after a repository call completes to avoid
	repeated store open/close cycles for consecutive API calls in the same process.
	The stores stay locked meanwhile, so another process using them waits. With
	`LORE_STORE_RETAIN` set to `1` or `true` in the environment of the process running
	the call, the stores are kept after every call whether or not this is set,
	unlocked, and the next call reloads them only if another process changed them. */
	StoreKeepAlive uint8
	/* Duration in seconds to keep store references alive, when `store_keep_alive` or
	`LORE_STORE_RETAIN` is set. 0 means use the default (10 seconds). */
	StoreKeepAliveSeconds uint64
	/* Force sync data to storage media during store flush */
	SyncData uint8
	/* Cache fragment payloads fetched from remote, and those written, in the local store, as
	a repository's `[store] cache_payloads` does for every command. Without either only state
	fragments and fragments flagged for local cache priority are retained */
	Cache uint8
	/* Authentication token to use instead of the one held in the secure token
	store. Authorization tokens are exchanged from it as they are needed.

	Supplying either token puts the call in external-credential mode: `identity`
	must be left empty, since it is read from the token. */
	IdentityToken LoreString
	/* Authorization token to use instead of exchanging one with the auth
	service. If given, will not perform token exchanges.

	Supplying either token puts the call in external-credential mode: `identity`
	must be left empty, since it is read from the token. */
	AccessToken LoreString
	/* How much an operation reports about what it cost.

	- `0` — no statistics event, and no per-fragment counters kept for one.
	- `1` — one statistics event when the operation finishes: a commit reports
	per-action file counts and the fragment, local-store and remote-store
	totals, a storage put or upload call its item counts and the same totals,
	and a push the fragments it deduplicated, copied and put.
	- `2` — also a `FragmentWrite` event per stored fragment, which describes
	the shape of what was written rather than its sums. One event per
	fragment is the cost of this level. A storage put or upload call sends
	none, so this level reports for it what level `1` does.

	A level above the highest known behaves as the highest known. */
	Stats uint32
	/* The token that cancels this call, from `lore_cancel_token_create`. With zero, or a value
	that names no token, only `lore_shutdown` cancels the call. */
	CancelToken LoreCancelToken
	/* How often an operation emits progress events, in milliseconds. Applies
	whatever `stats` is set to, statistics being reported once at the end
	rather than on an interval. Zero takes [`DEFAULT_EVENT_INTERVAL_MS`]. */
	EventIntervalMs uint64
	/* Which authentication path to take if the server advertises both its
	gRPC auth service and an OIDC issuer. */
	AuthMode LoreAuthMode
	/* Treat the remote as a trusted source, for a caller within its
	infrastructure where performance comes first: payloads fetched from it
	have only their sizes checked against their length, are never hashed,
	and are decompressed only where their content is read. A storage handle
	takes it from the globals it is opened with. Any non-zero value trusts
	the remote, so a caller zeroes the whole struct, padding included */
	TrustRemote uint8
	/* Have the call's flushes write the local stores' index in place, rather than replacing each
	of its files through a temporary file, which is faster where creating files is slow. If the
	process stops or a write fails while a file is being written, the store drops every entry
	that file held, including those of revisions and branches not yet pushed. Eviction and
	compaction replace the files they write whatever it says, and it is independent of
	`sync_data`, which syncs what is written either way. Any non-zero value writes in place */
	FastFlush uint8
	/* Fail at once with `LORE_ERROR_CODE_WOULD_BLOCK` where opening the instance would wait for
	another command or process using it; retry later. Once the instance is open, the call runs
	as without it. A write call also fails while an earlier write call of its process on the
	instance still flushes after completing, where that call changed the modified times the
	instance records. Any non-zero value fails rather than waits. */
	NoBlock uint8
}

func NewLoreGlobalArgs(opts LoreGlobalArgs) (LoreGlobalArgsFFI, func()) {
	valRepositoryPath, cleanupRepositoryPath := NewLoreString(opts.RepositoryPath)
	valWorkingDirectory, cleanupWorkingDirectory := NewLoreString(opts.WorkingDirectory)
	valCorrelationId, cleanupCorrelationId := NewLoreString(opts.CorrelationId)
	valIdentity, cleanupIdentity := NewLoreString(opts.Identity)
	valForce, cleanupForce := Newuint8(opts.Force)
	valOffline, cleanupOffline := Newuint8(opts.Offline)
	valLocal, cleanupLocal := Newuint8(opts.Local)
	valRemote, cleanupRemote := Newuint8(opts.Remote)
	valDryRun, cleanupDryRun := Newuint8(opts.DryRun)
	valSearchNearest, cleanupSearchNearest := Newuint8(opts.SearchNearest)
	valNoGc, cleanupNoGc := Newuint8(opts.NoGc)
	valInMemory, cleanupInMemory := Newuint8(opts.InMemory)
	valNoBackgroundFlush, cleanupNoBackgroundFlush := Newuint8(opts.NoBackgroundFlush)
	valStoreKeepAlive, cleanupStoreKeepAlive := Newuint8(opts.StoreKeepAlive)
	valSyncData, cleanupSyncData := Newuint8(opts.SyncData)
	valCache, cleanupCache := Newuint8(opts.Cache)
	valIdentityToken, cleanupIdentityToken := NewLoreString(opts.IdentityToken)
	valAccessToken, cleanupAccessToken := NewLoreString(opts.AccessToken)
	valTrustRemote, cleanupTrustRemote := Newuint8(opts.TrustRemote)
	valFastFlush, cleanupFastFlush := Newuint8(opts.FastFlush)
	valNoBlock, cleanupNoBlock := Newuint8(opts.NoBlock)

	cleanup := func() {
		cleanupRepositoryPath()
		cleanupWorkingDirectory()
		cleanupCorrelationId()
		cleanupIdentity()
		cleanupForce()
		cleanupOffline()
		cleanupLocal()
		cleanupRemote()
		cleanupDryRun()
		cleanupSearchNearest()
		cleanupNoGc()
		cleanupInMemory()
		cleanupNoBackgroundFlush()
		cleanupStoreKeepAlive()
		cleanupSyncData()
		cleanupCache()
		cleanupIdentityToken()
		cleanupAccessToken()
		cleanupTrustRemote()
		cleanupFastFlush()
		cleanupNoBlock()
	}

	return LoreGlobalArgsFFI{
		RepositoryPath:        valRepositoryPath,
		WorkingDirectory:      valWorkingDirectory,
		CorrelationId:         valCorrelationId,
		Identity:              valIdentity,
		Force:                 valForce,
		Offline:               valOffline,
		Local:                 valLocal,
		Remote:                valRemote,
		DryRun:                valDryRun,
		MaxConnections:        opts.MaxConnections,
		SearchLimit:           opts.SearchLimit,
		SearchNearest:         valSearchNearest,
		NoGc:                  valNoGc,
		InMemory:              valInMemory,
		NoBackgroundFlush:     valNoBackgroundFlush,
		FileCountLimit:        opts.FileCountLimit,
		FileSizeLimit:         opts.FileSizeLimit,
		CompressTaskLimit:     opts.CompressTaskLimit,
		StoreKeepAlive:        valStoreKeepAlive,
		StoreKeepAliveSeconds: opts.StoreKeepAliveSeconds,
		SyncData:              valSyncData,
		Cache:                 valCache,
		IdentityToken:         valIdentityToken,
		AccessToken:           valAccessToken,
		Stats:                 opts.Stats,
		CancelToken:           opts.CancelToken,
		EventIntervalMs:       opts.EventIntervalMs,
		AuthMode:              opts.AuthMode,
		TrustRemote:           valTrustRemote,
		FastFlush:             valFastFlush,
		NoBlock:               valNoBlock,
	}, cleanup
}

type LoreAuthUserInfoArgs struct {
	/* User IDs to resolve; empty resolves the current user locally */
	UserIds []string
}

type LoreAuthUserInfoArgsFFI struct {
	/* User IDs to resolve; empty resolves the current user locally */
	UserIds LoreStringArrayFFI
}

func NewLoreAuthUserInfoArgs(opts LoreAuthUserInfoArgs) (LoreAuthUserInfoArgsFFI, func()) {
	valUserIds, cleanupUserIds := NewLoreStringArray(opts.UserIds)

	cleanup := func() {
		cleanupUserIds()
	}

	return LoreAuthUserInfoArgsFFI{
		UserIds: valUserIds,
	}, cleanup
}

type LoreAuthLoginWithTokenArgs struct {
	/* Remote URL; empty resolves from the repository config */
	RemoteUrl string
	/* Authentication token */
	Token string
	/* Token type */
	TokenType string
	/* Auth service URL with scheme (e.g. `ucs-auth://auth.example.com`); used
	directly when non-empty, required when no remote URL is available */
	AuthUrl string
	/* Client ID of a confidential client registered with the auth service. When
	non-empty, logs in as that client with `client_secret`, and `token` and
	`token_type` must be empty */
	ClientId string
	/* Secret of the client `client_id` names */
	ClientSecret string
}

type LoreAuthLoginWithTokenArgsFFI struct {
	/* Remote URL; empty resolves from the repository config */
	RemoteUrl LoreString
	/* Authentication token */
	Token LoreString
	/* Token type */
	TokenType LoreString
	/* Auth service URL with scheme (e.g. `ucs-auth://auth.example.com`); used
	directly when non-empty, required when no remote URL is available */
	AuthUrl LoreString
	/* Client ID of a confidential client registered with the auth service. When
	non-empty, logs in as that client with `client_secret`, and `token` and
	`token_type` must be empty */
	ClientId LoreString
	/* Secret of the client `client_id` names */
	ClientSecret LoreString
}

func NewLoreAuthLoginWithTokenArgs(opts LoreAuthLoginWithTokenArgs) (LoreAuthLoginWithTokenArgsFFI, func()) {
	valRemoteUrl, cleanupRemoteUrl := NewLoreString(opts.RemoteUrl)
	valToken, cleanupToken := NewLoreString(opts.Token)
	valTokenType, cleanupTokenType := NewLoreString(opts.TokenType)
	valAuthUrl, cleanupAuthUrl := NewLoreString(opts.AuthUrl)
	valClientId, cleanupClientId := NewLoreString(opts.ClientId)
	valClientSecret, cleanupClientSecret := NewLoreString(opts.ClientSecret)

	cleanup := func() {
		cleanupRemoteUrl()
		cleanupToken()
		cleanupTokenType()
		cleanupAuthUrl()
		cleanupClientId()
		cleanupClientSecret()
	}

	return LoreAuthLoginWithTokenArgsFFI{
		RemoteUrl:    valRemoteUrl,
		Token:        valToken,
		TokenType:    valTokenType,
		AuthUrl:      valAuthUrl,
		ClientId:     valClientId,
		ClientSecret: valClientSecret,
	}, cleanup
}

type LoreAuthListArgs struct {
	/* Include the decrypted cached token in each identity */
	WithToken bool
}

type LoreAuthListArgsFFI struct {
	/* Include the decrypted cached token in each identity */
	WithToken uint8
}

func NewLoreAuthListArgs(opts LoreAuthListArgs) (LoreAuthListArgsFFI, func()) {
	valWithToken, cleanupWithToken := Newuint8(opts.WithToken)

	cleanup := func() {
		cleanupWithToken()
	}

	return LoreAuthListArgsFFI{
		WithToken: valWithToken,
	}, cleanup
}

type LoreAuthLogoutArgs struct {
	/* Auth service URL; empty resolves from the repository */
	AuthUrl string
	/* Resource ID (e.g. `urc-{id}`); empty removes all tokens for the auth URL */
	Resource string
	/* User identity to remove; empty removes all identities */
	UserId string
}

type LoreAuthLogoutArgsFFI struct {
	/* Auth service URL; empty resolves from the repository */
	AuthUrl LoreString
	/* Resource ID (e.g. `urc-{id}`); empty removes all tokens for the auth URL */
	Resource LoreString
	/* User identity to remove; empty removes all identities */
	UserId LoreString
}

func NewLoreAuthLogoutArgs(opts LoreAuthLogoutArgs) (LoreAuthLogoutArgsFFI, func()) {
	valAuthUrl, cleanupAuthUrl := NewLoreString(opts.AuthUrl)
	valResource, cleanupResource := NewLoreString(opts.Resource)
	valUserId, cleanupUserId := NewLoreString(opts.UserId)

	cleanup := func() {
		cleanupAuthUrl()
		cleanupResource()
		cleanupUserId()
	}

	return LoreAuthLogoutArgsFFI{
		AuthUrl:  valAuthUrl,
		Resource: valResource,
		UserId:   valUserId,
	}, cleanup
}

type LoreAuthClearArgs struct {
	Unused bool
}

type LoreAuthClearArgsFFI struct {
	Unused uint8
}

func NewLoreAuthClearArgs(opts LoreAuthClearArgs) (LoreAuthClearArgsFFI, func()) {
	valUnused, cleanupUnused := Newuint8(opts.Unused)

	cleanup := func() {
		cleanupUnused()
	}

	return LoreAuthClearArgsFFI{
		Unused: valUnused,
	}, cleanup
}

type LoreAuthLocalUserInfoArgs struct {
	/* Auth service remote URL; empty resolves from the repository's remote environment */
	AuthEndpoint string
	/* User identities to resolve; empty resolves the current user */
	UserIds []string
	/* Include the cached identity token string in `AuthUserToken` events */
	WithIdentityToken bool
	/* Emit the repository's authorization (access) token. Requires running
	inside a repository */
	WithAccessToken bool
	/* Emit the claims of the repository's authorization (access) token.
	Requires running inside a repository */
	WithClaims bool
}

type LoreAuthLocalUserInfoArgsFFI struct {
	/* Auth service remote URL; empty resolves from the repository's remote environment */
	AuthEndpoint LoreString
	/* User identities to resolve; empty resolves the current user */
	UserIds LoreStringArrayFFI
	/* Include the cached identity token string in `AuthUserToken` events */
	WithIdentityToken uint8
	/* Emit the repository's authorization (access) token. Requires running
	inside a repository */
	WithAccessToken uint8
	/* Emit the claims of the repository's authorization (access) token.
	Requires running inside a repository */
	WithClaims uint8
}

func NewLoreAuthLocalUserInfoArgs(opts LoreAuthLocalUserInfoArgs) (LoreAuthLocalUserInfoArgsFFI, func()) {
	valAuthEndpoint, cleanupAuthEndpoint := NewLoreString(opts.AuthEndpoint)
	valUserIds, cleanupUserIds := NewLoreStringArray(opts.UserIds)
	valWithIdentityToken, cleanupWithIdentityToken := Newuint8(opts.WithIdentityToken)
	valWithAccessToken, cleanupWithAccessToken := Newuint8(opts.WithAccessToken)
	valWithClaims, cleanupWithClaims := Newuint8(opts.WithClaims)

	cleanup := func() {
		cleanupAuthEndpoint()
		cleanupUserIds()
		cleanupWithIdentityToken()
		cleanupWithAccessToken()
		cleanupWithClaims()
	}

	return LoreAuthLocalUserInfoArgsFFI{
		AuthEndpoint:      valAuthEndpoint,
		UserIds:           valUserIds,
		WithIdentityToken: valWithIdentityToken,
		WithAccessToken:   valWithAccessToken,
		WithClaims:        valWithClaims,
	}, cleanup
}

type LoreAuthLoginInteractiveArgs struct {
	/* Remote URL; empty resolves from the repository config */
	RemoteUrl string
	/* Emit the login URL instead of opening a browser */
	NoBrowser bool
	/* Return the stored login instead of starting a new one while its session is valid */
	ReuseSession bool
}

type LoreAuthLoginInteractiveArgsFFI struct {
	/* Remote URL; empty resolves from the repository config */
	RemoteUrl LoreString
	/* Emit the login URL instead of opening a browser */
	NoBrowser uint8
	/* Return the stored login instead of starting a new one while its session is valid */
	ReuseSession uint8
}

func NewLoreAuthLoginInteractiveArgs(opts LoreAuthLoginInteractiveArgs) (LoreAuthLoginInteractiveArgsFFI, func()) {
	valRemoteUrl, cleanupRemoteUrl := NewLoreString(opts.RemoteUrl)
	valNoBrowser, cleanupNoBrowser := Newuint8(opts.NoBrowser)
	valReuseSession, cleanupReuseSession := Newuint8(opts.ReuseSession)

	cleanup := func() {
		cleanupRemoteUrl()
		cleanupNoBrowser()
		cleanupReuseSession()
	}

	return LoreAuthLoginInteractiveArgsFFI{
		RemoteUrl:    valRemoteUrl,
		NoBrowser:    valNoBrowser,
		ReuseSession: valReuseSession,
	}, cleanup
}

type LoreBranchCreateArgs struct {
	/* Name of the branch */
	Branch string
	/* Category of the branch */
	Category string
	/* Optional explicit branch ID (hex-encoded 16-byte context) */
	Id string
	/* Optional scope to create the branch in, by ID or by name; empty for the scope the branch
	inherits from its parent, or keeps where the create restores it */
	Scope string
}

type LoreBranchCreateArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
	/* Category of the branch */
	Category LoreString
	/* Optional explicit branch ID (hex-encoded 16-byte context) */
	Id LoreString
	/* Optional scope to create the branch in, by ID or by name; empty for the scope the branch
	inherits from its parent, or keeps where the create restores it */
	Scope LoreString
}

func NewLoreBranchCreateArgs(opts LoreBranchCreateArgs) (LoreBranchCreateArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valCategory, cleanupCategory := NewLoreString(opts.Category)
	valId, cleanupId := NewLoreString(opts.Id)
	valScope, cleanupScope := NewLoreString(opts.Scope)

	cleanup := func() {
		cleanupBranch()
		cleanupCategory()
		cleanupId()
		cleanupScope()
	}

	return LoreBranchCreateArgsFFI{
		Branch:   valBranch,
		Category: valCategory,
		Id:       valId,
		Scope:    valScope,
	}, cleanup
}

type LoreBranchInfoArgs struct {
	/* Name of the branch */
	Branch string
	/* Optional path of a link whose repository the branch belongs to */
	Link string
}

type LoreBranchInfoArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
	/* Optional path of a link whose repository the branch belongs to */
	Link LoreString
}

func NewLoreBranchInfoArgs(opts LoreBranchInfoArgs) (LoreBranchInfoArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valLink, cleanupLink := NewLoreString(opts.Link)

	cleanup := func() {
		cleanupBranch()
		cleanupLink()
	}

	return LoreBranchInfoArgsFFI{
		Branch: valBranch,
		Link:   valLink,
	}, cleanup
}

type LoreBranchDiffArgs struct {
	/* Source branch name */
	Source string
	/* Target branch name */
	Target string
	/* Optional path in the repository to limit the diff to */
	Path string
	/* Attempt to auto resolve conflicts */
	AutoResolve bool
	/* Send each listed file's patch, where it has one, after the file's event */
	FileDiff bool
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol bool
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline bool
}

type LoreBranchDiffArgsFFI struct {
	/* Source branch name */
	Source LoreString
	/* Target branch name */
	Target LoreString
	/* Optional path in the repository to limit the diff to */
	Path LoreString
	/* Attempt to auto resolve conflicts */
	AutoResolve uint8
	/* Send each listed file's patch, where it has one, after the file's event */
	FileDiff uint8
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol uint8
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline uint8
}

func NewLoreBranchDiffArgs(opts LoreBranchDiffArgs) (LoreBranchDiffArgsFFI, func()) {
	valSource, cleanupSource := NewLoreString(opts.Source)
	valTarget, cleanupTarget := NewLoreString(opts.Target)
	valPath, cleanupPath := NewLoreString(opts.Path)
	valAutoResolve, cleanupAutoResolve := Newuint8(opts.AutoResolve)
	valFileDiff, cleanupFileDiff := Newuint8(opts.FileDiff)
	valIgnoreWhitespaceEol, cleanupIgnoreWhitespaceEol := Newuint8(opts.IgnoreWhitespaceEol)
	valIgnoreWhitespaceInline, cleanupIgnoreWhitespaceInline := Newuint8(opts.IgnoreWhitespaceInline)

	cleanup := func() {
		cleanupSource()
		cleanupTarget()
		cleanupPath()
		cleanupAutoResolve()
		cleanupFileDiff()
		cleanupIgnoreWhitespaceEol()
		cleanupIgnoreWhitespaceInline()
	}

	return LoreBranchDiffArgsFFI{
		Source:                 valSource,
		Target:                 valTarget,
		Path:                   valPath,
		AutoResolve:            valAutoResolve,
		FileDiff:               valFileDiff,
		ContextLines:           opts.ContextLines,
		IgnoreWhitespaceEol:    valIgnoreWhitespaceEol,
		IgnoreWhitespaceInline: valIgnoreWhitespaceInline,
	}, cleanup
}

type LoreBranchProtectArgs struct {
	/* Name of the branch */
	Branch string
}

type LoreBranchProtectArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
}

func NewLoreBranchProtectArgs(opts LoreBranchProtectArgs) (LoreBranchProtectArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupBranch()
	}

	return LoreBranchProtectArgsFFI{
		Branch: valBranch,
	}, cleanup
}

type LoreBranchUnprotectArgs struct {
	/* Name of the branch */
	Branch string
}

type LoreBranchUnprotectArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
}

func NewLoreBranchUnprotectArgs(opts LoreBranchUnprotectArgs) (LoreBranchUnprotectArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupBranch()
	}

	return LoreBranchUnprotectArgsFFI{
		Branch: valBranch,
	}, cleanup
}

type LoreBranchArchiveArgs struct {
	/* Name of the branch */
	Branch string
	/* If set, archive only in this layer (mount path relative to repo root) */
	Layer string
	/* Also archive the branch in every configured layer */
	IncludeLayers bool
	/* If set, archive only in this link (mount path relative to repo root) */
	Link string
	/* Also archive the branch in every configured link */
	IncludeLinks bool
}

type LoreBranchArchiveArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
	/* If set, archive only in this layer (mount path relative to repo root) */
	Layer LoreString
	/* Also archive the branch in every configured layer */
	IncludeLayers uint8
	/* If set, archive only in this link (mount path relative to repo root) */
	Link LoreString
	/* Also archive the branch in every configured link */
	IncludeLinks uint8
}

func NewLoreBranchArchiveArgs(opts LoreBranchArchiveArgs) (LoreBranchArchiveArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valLayer, cleanupLayer := NewLoreString(opts.Layer)
	valIncludeLayers, cleanupIncludeLayers := Newuint8(opts.IncludeLayers)
	valLink, cleanupLink := NewLoreString(opts.Link)
	valIncludeLinks, cleanupIncludeLinks := Newuint8(opts.IncludeLinks)

	cleanup := func() {
		cleanupBranch()
		cleanupLayer()
		cleanupIncludeLayers()
		cleanupLink()
		cleanupIncludeLinks()
	}

	return LoreBranchArchiveArgsFFI{
		Branch:        valBranch,
		Layer:         valLayer,
		IncludeLayers: valIncludeLayers,
		Link:          valLink,
		IncludeLinks:  valIncludeLinks,
	}, cleanup
}

type LoreBranchListArgs struct {
	/* Include archived local branches in listing */
	Archived bool
}

type LoreBranchListArgsFFI struct {
	/* Include archived local branches in listing */
	Archived uint8
}

func NewLoreBranchListArgs(opts LoreBranchListArgs) (LoreBranchListArgsFFI, func()) {
	valArchived, cleanupArchived := Newuint8(opts.Archived)

	cleanup := func() {
		cleanupArchived()
	}

	return LoreBranchListArgsFFI{
		Archived: valArchived,
	}, cleanup
}

type LoreBranchMergeAbortArgs struct {
	/* Optional link path for link-scoped abort */
	Link string
	/* Abort only the main repository merge, keeping link pin updates */
	IgnoreLinks bool
}

type LoreBranchMergeAbortArgsFFI struct {
	/* Optional link path for link-scoped abort */
	Link LoreString
	/* Abort only the main repository merge, keeping link pin updates */
	IgnoreLinks uint8
}

func NewLoreBranchMergeAbortArgs(opts LoreBranchMergeAbortArgs) (LoreBranchMergeAbortArgsFFI, func()) {
	valLink, cleanupLink := NewLoreString(opts.Link)
	valIgnoreLinks, cleanupIgnoreLinks := Newuint8(opts.IgnoreLinks)

	cleanup := func() {
		cleanupLink()
		cleanupIgnoreLinks()
	}

	return LoreBranchMergeAbortArgsFFI{
		Link:        valLink,
		IgnoreLinks: valIgnoreLinks,
	}, cleanup
}

type LoreBranchMergeConflictsListArgs struct {
	Unused int
}

type LoreBranchMergeConflictsListArgsFFI struct {
	Unused int
}

func NewLoreBranchMergeConflictsListArgs(opts LoreBranchMergeConflictsListArgs) (LoreBranchMergeConflictsListArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreBranchMergeConflictsListArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreBranchMergeUnresolveArgs struct {
	/* Paths to mark unresolved */
	Paths []string
}

type LoreBranchMergeUnresolveArgsFFI struct {
	/* Paths to mark unresolved */
	Paths LoreStringArrayFFI
}

func NewLoreBranchMergeUnresolveArgs(opts LoreBranchMergeUnresolveArgs) (LoreBranchMergeUnresolveArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreBranchMergeUnresolveArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreBranchMergeIntoArgs struct {
	/* Name of the target branch to merge into */
	Branch string
	/* ID of the target branch to merge into */
	BranchId LoreContext
	/* Commit message for the auto-commit */
	Message string
	/* Optional link path for link-scoped merge into */
	Link string
	/* Merge only the main repository, skipping all linked repositories */
	IgnoreLinks bool
	/* Metadata keys to carry from the current branch onto the revision
	created on the target branch. Empty carries nothing; the single entry
	`*` carries every key that is not reserved to the merge itself. */
	InheritMetadata []string
}

type LoreBranchMergeIntoArgsFFI struct {
	/* Name of the target branch to merge into */
	Branch LoreString
	/* ID of the target branch to merge into */
	BranchId LoreContext
	/* Commit message for the auto-commit */
	Message LoreString
	/* Optional link path for link-scoped merge into */
	Link LoreString
	/* Merge only the main repository, skipping all linked repositories */
	IgnoreLinks uint8
	/* Metadata keys to carry from the current branch onto the revision
	created on the target branch. Empty carries nothing; the single entry
	`*` carries every key that is not reserved to the merge itself. */
	InheritMetadata LoreStringArrayFFI
}

func NewLoreBranchMergeIntoArgs(opts LoreBranchMergeIntoArgs) (LoreBranchMergeIntoArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valLink, cleanupLink := NewLoreString(opts.Link)
	valIgnoreLinks, cleanupIgnoreLinks := Newuint8(opts.IgnoreLinks)
	valInheritMetadata, cleanupInheritMetadata := NewLoreStringArray(opts.InheritMetadata)

	cleanup := func() {
		cleanupBranch()
		cleanupMessage()
		cleanupLink()
		cleanupIgnoreLinks()
		cleanupInheritMetadata()
	}

	return LoreBranchMergeIntoArgsFFI{
		Branch:          valBranch,
		BranchId:        opts.BranchId,
		Message:         valMessage,
		Link:            valLink,
		IgnoreLinks:     valIgnoreLinks,
		InheritMetadata: valInheritMetadata,
	}, cleanup
}

type LoreBranchMergeResolveArgs struct {
	/* Paths to mark resolved */
	Paths []string
}

type LoreBranchMergeResolveArgsFFI struct {
	/* Paths to mark resolved */
	Paths LoreStringArrayFFI
}

func NewLoreBranchMergeResolveArgs(opts LoreBranchMergeResolveArgs) (LoreBranchMergeResolveArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreBranchMergeResolveArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreBranchMergeResolveMineArgs struct {
	/* Paths to resolve as "mine" */
	Paths []string
}

type LoreBranchMergeResolveMineArgsFFI struct {
	/* Paths to resolve as "mine" */
	Paths LoreStringArrayFFI
}

func NewLoreBranchMergeResolveMineArgs(opts LoreBranchMergeResolveMineArgs) (LoreBranchMergeResolveMineArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreBranchMergeResolveMineArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreBranchMergeResolveTheirsArgs struct {
	/* Paths to resolve as "theirs" */
	Paths []string
}

type LoreBranchMergeResolveTheirsArgsFFI struct {
	/* Paths to resolve as "theirs" */
	Paths LoreStringArrayFFI
}

func NewLoreBranchMergeResolveTheirsArgs(opts LoreBranchMergeResolveTheirsArgs) (LoreBranchMergeResolveTheirsArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreBranchMergeResolveTheirsArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreBranchMergeRestartArgs struct {
	/* Paths to re-materialize */
	Paths []string
}

type LoreBranchMergeRestartArgsFFI struct {
	/* Paths to re-materialize */
	Paths LoreStringArrayFFI
}

func NewLoreBranchMergeRestartArgs(opts LoreBranchMergeRestartArgs) (LoreBranchMergeRestartArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreBranchMergeRestartArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreBranchMergeStartArgs struct {
	/* Name of the source branch to merge into the current branch */
	Branch string
	/* Message to use for an auto commit if no conflicts arise */
	Message string
	/* Disable auto commit even if no conflicts arise */
	NoCommit bool
	/* Optional link path for link-scoped merge */
	Link string
	/* Merge only the main repository, skipping all linked repositories */
	IgnoreLinks bool
	/* Metadata keys to carry from the source revision onto the merge
	revision. Empty carries nothing; the single entry `*` carries every
	key that is not reserved to the merge itself. */
	InheritMetadata []string
	/* Array of link relative paths that have specific auto commit messages */
	LinkPaths []string
	/* Array of messages corresponding to each link path (parallel array with `link_paths`) */
	LinkMessages []string
}

type LoreBranchMergeStartArgsFFI struct {
	/* Name of the source branch to merge into the current branch */
	Branch LoreString
	/* Message to use for an auto commit if no conflicts arise */
	Message LoreString
	/* Disable auto commit even if no conflicts arise */
	NoCommit uint8
	/* Optional link path for link-scoped merge */
	Link LoreString
	/* Merge only the main repository, skipping all linked repositories */
	IgnoreLinks uint8
	/* Metadata keys to carry from the source revision onto the merge
	revision. Empty carries nothing; the single entry `*` carries every
	key that is not reserved to the merge itself. */
	InheritMetadata LoreStringArrayFFI
	/* Array of link relative paths that have specific auto commit messages */
	LinkPaths LoreStringArrayFFI
	/* Array of messages corresponding to each link path (parallel array with `link_paths`) */
	LinkMessages LoreStringArrayFFI
}

func NewLoreBranchMergeStartArgs(opts LoreBranchMergeStartArgs) (LoreBranchMergeStartArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valNoCommit, cleanupNoCommit := Newuint8(opts.NoCommit)
	valLink, cleanupLink := NewLoreString(opts.Link)
	valIgnoreLinks, cleanupIgnoreLinks := Newuint8(opts.IgnoreLinks)
	valInheritMetadata, cleanupInheritMetadata := NewLoreStringArray(opts.InheritMetadata)
	valLinkPaths, cleanupLinkPaths := NewLoreStringArray(opts.LinkPaths)
	valLinkMessages, cleanupLinkMessages := NewLoreStringArray(opts.LinkMessages)

	cleanup := func() {
		cleanupBranch()
		cleanupMessage()
		cleanupNoCommit()
		cleanupLink()
		cleanupIgnoreLinks()
		cleanupInheritMetadata()
		cleanupLinkPaths()
		cleanupLinkMessages()
	}

	return LoreBranchMergeStartArgsFFI{
		Branch:          valBranch,
		Message:         valMessage,
		NoCommit:        valNoCommit,
		Link:            valLink,
		IgnoreLinks:     valIgnoreLinks,
		InheritMetadata: valInheritMetadata,
		LinkPaths:       valLinkPaths,
		LinkMessages:    valLinkMessages,
	}, cleanup
}

type LoreBranchSwitchArgs struct {
	/* Name of the branch */
	Branch string
	/* Hash of the revision */
	Revision string
	/* Reset local modified files to match the incoming revision */
	Reset bool
	/* Only update anchor tracking without modifying or verifying files */
	Bare bool
}

type LoreBranchSwitchArgsFFI struct {
	/* Name of the branch */
	Branch LoreString
	/* Hash of the revision */
	Revision LoreString
	/* Reset local modified files to match the incoming revision */
	Reset uint8
	/* Only update anchor tracking without modifying or verifying files */
	Bare uint8
}

func NewLoreBranchSwitchArgs(opts LoreBranchSwitchArgs) (LoreBranchSwitchArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valReset, cleanupReset := Newuint8(opts.Reset)
	valBare, cleanupBare := Newuint8(opts.Bare)

	cleanup := func() {
		cleanupBranch()
		cleanupRevision()
		cleanupReset()
		cleanupBare()
	}

	return LoreBranchSwitchArgsFFI{
		Branch:   valBranch,
		Revision: valRevision,
		Reset:    valReset,
		Bare:     valBare,
	}, cleanup
}

type LoreBranchResetArgs struct {
	/* Revision to reset the local LATEST pointer to */
	Revision string
	/* Branch to reset, current branch if empty */
	Branch string
}

type LoreBranchResetArgsFFI struct {
	/* Revision to reset the local LATEST pointer to */
	Revision LoreString
	/* Branch to reset, current branch if empty */
	Branch LoreString
}

func NewLoreBranchResetArgs(opts LoreBranchResetArgs) (LoreBranchResetArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupRevision()
		cleanupBranch()
	}

	return LoreBranchResetArgsFFI{
		Revision: valRevision,
		Branch:   valBranch,
	}, cleanup
}

type LoreBranchLatestListArgs struct {
	/* Branch to list, current branch if empty */
	Branch string
	/* Maximum entries to return (`0` uses the default of 30) */
	Limit uint32
}

type LoreBranchLatestListArgsFFI struct {
	/* Branch to list, current branch if empty */
	Branch LoreString
	/* Maximum entries to return (`0` uses the default of 30) */
	Limit uint32
}

func NewLoreBranchLatestListArgs(opts LoreBranchLatestListArgs) (LoreBranchLatestListArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupBranch()
	}

	return LoreBranchLatestListArgsFFI{
		Branch: valBranch,
		Limit:  opts.Limit,
	}, cleanup
}

type LoreBranchPushArgs struct {
	/* Optional branch to push, current branch if not given */
	Branch string
	/* Allow the server to fast-forward merge if the target branch head has moved */
	FastForwardMerge bool
}

type LoreBranchPushArgsFFI struct {
	/* Optional branch to push, current branch if not given */
	Branch LoreString
	/* Allow the server to fast-forward merge if the target branch head has moved */
	FastForwardMerge uint8
}

func NewLoreBranchPushArgs(opts LoreBranchPushArgs) (LoreBranchPushArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valFastForwardMerge, cleanupFastForwardMerge := Newuint8(opts.FastForwardMerge)

	cleanup := func() {
		cleanupBranch()
		cleanupFastForwardMerge()
	}

	return LoreBranchPushArgsFFI{
		Branch:           valBranch,
		FastForwardMerge: valFastForwardMerge,
	}, cleanup
}

type LoreBranchMetadataGetArgs struct {
	/* Branch name or identifier */
	Branch string
	/* Metadata key (empty string lists all) */
	Key string
}

type LoreBranchMetadataGetArgsFFI struct {
	/* Branch name or identifier */
	Branch LoreString
	/* Metadata key (empty string lists all) */
	Key LoreString
}

func NewLoreBranchMetadataGetArgs(opts LoreBranchMetadataGetArgs) (LoreBranchMetadataGetArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupBranch()
		cleanupKey()
	}

	return LoreBranchMetadataGetArgsFFI{
		Branch: valBranch,
		Key:    valKey,
	}, cleanup
}

type LoreBranchMetadataSetArgs struct {
	/* Branch name or identifier */
	Branch string
	/* Metadata keys to set (parallel with `values`/`formats`) */
	Keys []string
	/* Values to set, one per key (decoded per the matching `formats` entry). A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values []string
	/* Value type for each key, one per key */
	Formats LoreMetadataTypeArray
}

type LoreBranchMetadataSetArgsFFI struct {
	/* Branch name or identifier */
	Branch LoreString
	/* Metadata keys to set (parallel with `values`/`formats`) */
	Keys LoreStringArrayFFI
	/* Values to set, one per key (decoded per the matching `formats` entry). A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values LoreStringArrayFFI
	/* Value type for each key, one per key */
	Formats LoreMetadataTypeArrayFFI
}

func NewLoreBranchMetadataSetArgs(opts LoreBranchMetadataSetArgs) (LoreBranchMetadataSetArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)
	valValues, cleanupValues := NewLoreStringArray(opts.Values)
	valFormats, cleanupFormats := NewLoreMetadataTypeArray(opts.Formats)

	cleanup := func() {
		cleanupBranch()
		cleanupKeys()
		cleanupValues()
		cleanupFormats()
	}

	return LoreBranchMetadataSetArgsFFI{
		Branch:  valBranch,
		Keys:    valKeys,
		Values:  valValues,
		Formats: valFormats,
	}, cleanup
}

type LoreBranchMetadataClearArgs struct {
	/* Branch name or identifier */
	Branch string
	/* Keys to clear (empty array clears all user-defined keys) */
	Keys []string
}

type LoreBranchMetadataClearArgsFFI struct {
	/* Branch name or identifier */
	Branch LoreString
	/* Keys to clear (empty array clears all user-defined keys) */
	Keys LoreStringArrayFFI
}

func NewLoreBranchMetadataClearArgs(opts LoreBranchMetadataClearArgs) (LoreBranchMetadataClearArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)

	cleanup := func() {
		cleanupBranch()
		cleanupKeys()
	}

	return LoreBranchMetadataClearArgsFFI{
		Branch: valBranch,
		Keys:   valKeys,
	}, cleanup
}

type LoreFileInfoArgs struct {
	/* Array of paths */
	Paths []string
	/* Revision to get info for */
	Revision string
	/* Calculate the filtered local filesystem hash and size */
	Local bool
	/* Calculate the filtered repository size */
	Filtered bool
}

type LoreFileInfoArgsFFI struct {
	/* Array of paths */
	Paths LoreStringArrayFFI
	/* Revision to get info for */
	Revision LoreString
	/* Calculate the filtered local filesystem hash and size */
	Local uint8
	/* Calculate the filtered repository size */
	Filtered uint8
}

func NewLoreFileInfoArgs(opts LoreFileInfoArgs) (LoreFileInfoArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valLocal, cleanupLocal := Newuint8(opts.Local)
	valFiltered, cleanupFiltered := Newuint8(opts.Filtered)

	cleanup := func() {
		cleanupPaths()
		cleanupRevision()
		cleanupLocal()
		cleanupFiltered()
	}

	return LoreFileInfoArgsFFI{
		Paths:    valPaths,
		Revision: valRevision,
		Local:    valLocal,
		Filtered: valFiltered,
	}, cleanup
}

type LoreFileDiffArgs struct {
	/* An array of paths */
	Paths []string
	/* Source revision */
	SourceRevision string
	/* Target revision */
	TargetRevision string
	/* Produce three-way merge output with conflict markers */
	Diff3 bool
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol bool
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline bool
}

type LoreFileDiffArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
	/* Source revision */
	SourceRevision LoreString
	/* Target revision */
	TargetRevision LoreString
	/* Produce three-way merge output with conflict markers */
	Diff3 uint8
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol uint8
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline uint8
}

func NewLoreFileDiffArgs(opts LoreFileDiffArgs) (LoreFileDiffArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valSourceRevision, cleanupSourceRevision := NewLoreString(opts.SourceRevision)
	valTargetRevision, cleanupTargetRevision := NewLoreString(opts.TargetRevision)
	valDiff3, cleanupDiff3 := Newuint8(opts.Diff3)
	valIgnoreWhitespaceEol, cleanupIgnoreWhitespaceEol := Newuint8(opts.IgnoreWhitespaceEol)
	valIgnoreWhitespaceInline, cleanupIgnoreWhitespaceInline := Newuint8(opts.IgnoreWhitespaceInline)

	cleanup := func() {
		cleanupPaths()
		cleanupSourceRevision()
		cleanupTargetRevision()
		cleanupDiff3()
		cleanupIgnoreWhitespaceEol()
		cleanupIgnoreWhitespaceInline()
	}

	return LoreFileDiffArgsFFI{
		Paths:                  valPaths,
		SourceRevision:         valSourceRevision,
		TargetRevision:         valTargetRevision,
		Diff3:                  valDiff3,
		ContextLines:           opts.ContextLines,
		IgnoreWhitespaceEol:    valIgnoreWhitespaceEol,
		IgnoreWhitespaceInline: valIgnoreWhitespaceInline,
	}, cleanup
}

type LoreFileHashArgs struct {
	/* An array of paths */
	Paths []string
}

type LoreFileHashArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
}

func NewLoreFileHashArgs(opts LoreFileHashArgs) (LoreFileHashArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreFileHashArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreFileHistoryArgs struct {
	/* A path to a file */
	Path string
	/* Optional revision specifier to start from */
	Revision string
	/* Restrict history to revisions on this branch */
	Branch string
	/* Number of revisions to list */
	Length uint32
	/* Number of revisions to search initially */
	Depth uint32
}

type LoreFileHistoryArgsFFI struct {
	/* A path to a file */
	Path LoreString
	/* Optional revision specifier to start from */
	Revision LoreString
	/* Restrict history to revisions on this branch */
	Branch LoreString
	/* Number of revisions to list */
	Length uint32
	/* Number of revisions to search initially */
	Depth uint32
}

func NewLoreFileHistoryArgs(opts LoreFileHistoryArgs) (LoreFileHistoryArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupPath()
		cleanupRevision()
		cleanupBranch()
	}

	return LoreFileHistoryArgsFFI{
		Path:     valPath,
		Revision: valRevision,
		Branch:   valBranch,
		Length:   opts.Length,
		Depth:    opts.Depth,
	}, cleanup
}

type LoreFileAuditArgs struct {
	/* A path to a file */
	Path string
	/* Revision to read the file at, in any form a revision specifier takes: a
	whole hash signature, `[branch]@<number>`, `[branch]@LATEST` or
	`<branch>@<hash>`, optionally followed by `~<count>` to step back that many
	parents. Empty reads the revision the instance is synced to and accounts for
	the file on disk */
	Revision string
	/* Revisions of the file's predecessor chain to walk, `0` for the default of
	100 and `UINT32_MAX` for the whole chain. Zero means the default rather
	than no limit, as `lore_file_history_args_t::length` does, so a
	zero-initialized value is bounded */
	MaxRevisions uint32
	/* Count a line that differs only in trailing whitespace as changed.
	Trailing whitespace is ignored by default, so the field is stated as the
	refusal and a zero-initialized value carries the default */
	NoIgnoreSpaceAtEol bool
	/* Collapse runs of internal whitespace to a single space before comparing,
	which leaves a reindented line with the revision that wrote its text */
	IgnoreSpaceChange bool
}

type LoreFileAuditArgsFFI struct {
	/* A path to a file */
	Path LoreString
	/* Revision to read the file at, in any form a revision specifier takes: a
	whole hash signature, `[branch]@<number>`, `[branch]@LATEST` or
	`<branch>@<hash>`, optionally followed by `~<count>` to step back that many
	parents. Empty reads the revision the instance is synced to and accounts for
	the file on disk */
	Revision LoreString
	/* Revisions of the file's predecessor chain to walk, `0` for the default of
	100 and `UINT32_MAX` for the whole chain. Zero means the default rather
	than no limit, as `lore_file_history_args_t::length` does, so a
	zero-initialized value is bounded */
	MaxRevisions uint32
	/* Count a line that differs only in trailing whitespace as changed.
	Trailing whitespace is ignored by default, so the field is stated as the
	refusal and a zero-initialized value carries the default */
	NoIgnoreSpaceAtEol uint8
	/* Collapse runs of internal whitespace to a single space before comparing,
	which leaves a reindented line with the revision that wrote its text */
	IgnoreSpaceChange uint8
}

func NewLoreFileAuditArgs(opts LoreFileAuditArgs) (LoreFileAuditArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valNoIgnoreSpaceAtEol, cleanupNoIgnoreSpaceAtEol := Newuint8(opts.NoIgnoreSpaceAtEol)
	valIgnoreSpaceChange, cleanupIgnoreSpaceChange := Newuint8(opts.IgnoreSpaceChange)

	cleanup := func() {
		cleanupPath()
		cleanupRevision()
		cleanupNoIgnoreSpaceAtEol()
		cleanupIgnoreSpaceChange()
	}

	return LoreFileAuditArgsFFI{
		Path:               valPath,
		Revision:           valRevision,
		MaxRevisions:       opts.MaxRevisions,
		NoIgnoreSpaceAtEol: valNoIgnoreSpaceAtEol,
		IgnoreSpaceChange:  valIgnoreSpaceChange,
	}, cleanup
}

type LoreFileMetadataClearArgs struct {
	/* Which file to clear metadata for */
	Path string
}

type LoreFileMetadataClearArgsFFI struct {
	/* Which file to clear metadata for */
	Path LoreString
}

func NewLoreFileMetadataClearArgs(opts LoreFileMetadataClearArgs) (LoreFileMetadataClearArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupPath()
	}

	return LoreFileMetadataClearArgsFFI{
		Path: valPath,
	}, cleanup
}

type LoreFileMetadataGetArgs struct {
	/* Revision to get metadata for */
	Revision string
	/* Where to get metadata for */
	Path string
	/* Metadata key */
	Key string
}

type LoreFileMetadataGetArgsFFI struct {
	/* Revision to get metadata for */
	Revision LoreString
	/* Where to get metadata for */
	Path LoreString
	/* Metadata key */
	Key LoreString
}

func NewLoreFileMetadataGetArgs(opts LoreFileMetadataGetArgs) (LoreFileMetadataGetArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valPath, cleanupPath := NewLoreString(opts.Path)
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupRevision()
		cleanupPath()
		cleanupKey()
	}

	return LoreFileMetadataGetArgsFFI{
		Revision: valRevision,
		Path:     valPath,
		Key:      valKey,
	}, cleanup
}

type LoreFileMetadataListArgs struct {
	/* What to list metadata for */
	Path string
	/* Revision to list metadata for */
	Revision string
}

type LoreFileMetadataListArgsFFI struct {
	/* What to list metadata for */
	Path LoreString
	/* Revision to list metadata for */
	Revision LoreString
}

func NewLoreFileMetadataListArgs(opts LoreFileMetadataListArgs) (LoreFileMetadataListArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)

	cleanup := func() {
		cleanupPath()
		cleanupRevision()
	}

	return LoreFileMetadataListArgsFFI{
		Path:     valPath,
		Revision: valRevision,
	}, cleanup
}

type LoreFileMetadataSetArgs struct {
	/* An array of paths */
	Paths []string
	/* An array of keys */
	Keys []string
	/* An array of values. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values []string
	/* Pointer to an array of formats */
	Formats LoreMetadataTypeArray
	/* Pointer to an array of entry counts per path */
	Entries LoreUint32Array
}

type LoreFileMetadataSetArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
	/* An array of keys */
	Keys LoreStringArrayFFI
	/* An array of values. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values LoreStringArrayFFI
	/* Pointer to an array of formats */
	Formats LoreMetadataTypeArrayFFI
	/* Pointer to an array of entry counts per path */
	Entries LoreUint32ArrayFFI
}

func NewLoreFileMetadataSetArgs(opts LoreFileMetadataSetArgs) (LoreFileMetadataSetArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)
	valValues, cleanupValues := NewLoreStringArray(opts.Values)
	valFormats, cleanupFormats := NewLoreMetadataTypeArray(opts.Formats)
	valEntries, cleanupEntries := NewLoreUint32Array(opts.Entries)

	cleanup := func() {
		cleanupPaths()
		cleanupKeys()
		cleanupValues()
		cleanupFormats()
		cleanupEntries()
	}

	return LoreFileMetadataSetArgsFFI{
		Paths:   valPaths,
		Keys:    valKeys,
		Values:  valValues,
		Formats: valFormats,
		Entries: valEntries,
	}, cleanup
}

type LoreFileUnmergeableSetArgs struct {
	/* Paths of the files, or of directories standing for every file below them */
	Paths []string
	/* The decision to give each file */
	Decision LoreUnmergeableDecision
}

type LoreFileUnmergeableSetArgsFFI struct {
	/* Paths of the files, or of directories standing for every file below them */
	Paths LoreStringArrayFFI
	/* The decision to give each file */
	Decision LoreUnmergeableDecision
}

func NewLoreFileUnmergeableSetArgs(opts LoreFileUnmergeableSetArgs) (LoreFileUnmergeableSetArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreFileUnmergeableSetArgsFFI{
		Paths:    valPaths,
		Decision: opts.Decision,
	}, cleanup
}

type LoreFileUnmergeableShowArgs struct {
	/* Paths of the files, or of directories standing for every file below them */
	Paths []string
}

type LoreFileUnmergeableShowArgsFFI struct {
	/* Paths of the files, or of directories standing for every file below them */
	Paths LoreStringArrayFFI
}

func NewLoreFileUnmergeableShowArgs(opts LoreFileUnmergeableShowArgs) (LoreFileUnmergeableShowArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreFileUnmergeableShowArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreFileResetArgs struct {
	/* Pointer to an array of paths */
	Paths []string
	/* Revision to reset files into */
	Revision string
	/* Delete what the revision does not hold within the view: untracked files, whatever the
	ignore file says, and files the view excludes. Nested repositories stay */
	Purge bool
}

type LoreFileResetArgsFFI struct {
	/* Pointer to an array of paths */
	Paths LoreStringArrayFFI
	/* Revision to reset files into */
	Revision LoreString
	/* Delete what the revision does not hold within the view: untracked files, whatever the
	ignore file says, and files the view excludes. Nested repositories stay */
	Purge uint8
}

func NewLoreFileResetArgs(opts LoreFileResetArgs) (LoreFileResetArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valPurge, cleanupPurge := Newuint8(opts.Purge)

	cleanup := func() {
		cleanupPaths()
		cleanupRevision()
		cleanupPurge()
	}

	return LoreFileResetArgsFFI{
		Paths:    valPaths,
		Revision: valRevision,
		Purge:    valPurge,
	}, cleanup
}

type LoreFileResetToLastMergedArgs struct {
	/* Pointer to an array of paths */
	Paths []string
	/* Branch whose last merge to reset to: a branch the current branch was created from, or one
	created from the current branch */
	Branch string
	/* Delete what the revision does not hold within the view: untracked files, whatever the
	ignore file says, and files the view excludes. Nested repositories stay */
	Purge bool
	/* Merge side to restore, 0 = resolved (the merge revision), 1 = self ("mine"), 2 = other ("theirs") */
	MergeSide uint32
}

type LoreFileResetToLastMergedArgsFFI struct {
	/* Pointer to an array of paths */
	Paths LoreStringArrayFFI
	/* Branch whose last merge to reset to: a branch the current branch was created from, or one
	created from the current branch */
	Branch LoreString
	/* Delete what the revision does not hold within the view: untracked files, whatever the
	ignore file says, and files the view excludes. Nested repositories stay */
	Purge uint8
	/* Merge side to restore, 0 = resolved (the merge revision), 1 = self ("mine"), 2 = other ("theirs") */
	MergeSide uint32
}

func NewLoreFileResetToLastMergedArgs(opts LoreFileResetToLastMergedArgs) (LoreFileResetToLastMergedArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valPurge, cleanupPurge := Newuint8(opts.Purge)

	cleanup := func() {
		cleanupPaths()
		cleanupBranch()
		cleanupPurge()
	}

	return LoreFileResetToLastMergedArgsFFI{
		Paths:     valPaths,
		Branch:    valBranch,
		Purge:     valPurge,
		MergeSide: opts.MergeSide,
	}, cleanup
}

type LoreFileStageArgs struct {
	/* An array of paths */
	Paths []string
	/* Case change handling, 0 = error, 1 = update filesystem (keep), 2 = update repository (rename) */
	CaseChange uint32
	/* Walk directory paths recursively on the filesystem, as the global `force` argument also
	does (no effect on file paths) */
	Scan bool
}

type LoreFileStageArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
	/* Case change handling, 0 = error, 1 = update filesystem (keep), 2 = update repository (rename) */
	CaseChange uint32
	/* Walk directory paths recursively on the filesystem, as the global `force` argument also
	does (no effect on file paths) */
	Scan uint8
}

func NewLoreFileStageArgs(opts LoreFileStageArgs) (LoreFileStageArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valScan, cleanupScan := Newuint8(opts.Scan)

	cleanup := func() {
		cleanupPaths()
		cleanupScan()
	}

	return LoreFileStageArgsFFI{
		Paths:      valPaths,
		CaseChange: opts.CaseChange,
		Scan:       valScan,
	}, cleanup
}

type LoreFileStageMergeArgs struct {
	/* Paths to files to stage as merge */
	Paths []string
}

type LoreFileStageMergeArgsFFI struct {
	/* Paths to files to stage as merge */
	Paths LoreStringArrayFFI
}

func NewLoreFileStageMergeArgs(opts LoreFileStageMergeArgs) (LoreFileStageMergeArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreFileStageMergeArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreFileStageMoveArgs struct {
	/* Original path of file */
	FromPath string
	/* New path of file */
	ToPath string
}

type LoreFileStageMoveArgsFFI struct {
	/* Original path of file */
	FromPath LoreString
	/* New path of file */
	ToPath LoreString
}

func NewLoreFileStageMoveArgs(opts LoreFileStageMoveArgs) (LoreFileStageMoveArgsFFI, func()) {
	valFromPath, cleanupFromPath := NewLoreString(opts.FromPath)
	valToPath, cleanupToPath := NewLoreString(opts.ToPath)

	cleanup := func() {
		cleanupFromPath()
		cleanupToPath()
	}

	return LoreFileStageMoveArgsFFI{
		FromPath: valFromPath,
		ToPath:   valToPath,
	}, cleanup
}

type LoreFileDirtyArgs struct {
	/* An array of paths */
	Paths []string
	/* Marks a file the current revision holds only where its name as the file system spells it
	differs from the name Lore holds for it, a rename marked with `lore dirty move` included,
	its size or its mode from that revision, or its modified time from its modified-time record.
	A file that matches has its dirty mark cleared, unless it is staged or marked moved, or lies
	in a folder of a linked repository that another link also mounts. No content is read, so a
	file with no record, or of a FUSE instance, is marked. */
	CheckDirty bool
}

type LoreFileDirtyArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
	/* Marks a file the current revision holds only where its name as the file system spells it
	differs from the name Lore holds for it, a rename marked with `lore dirty move` included,
	its size or its mode from that revision, or its modified time from its modified-time record.
	A file that matches has its dirty mark cleared, unless it is staged or marked moved, or lies
	in a folder of a linked repository that another link also mounts. No content is read, so a
	file with no record, or of a FUSE instance, is marked. */
	CheckDirty uint8
}

func NewLoreFileDirtyArgs(opts LoreFileDirtyArgs) (LoreFileDirtyArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valCheckDirty, cleanupCheckDirty := Newuint8(opts.CheckDirty)

	cleanup := func() {
		cleanupPaths()
		cleanupCheckDirty()
	}

	return LoreFileDirtyArgsFFI{
		Paths:      valPaths,
		CheckDirty: valCheckDirty,
	}, cleanup
}

type LoreFileDirtyMoveArgs struct {
	/* Original path of file */
	FromPath string
	/* New path of file */
	ToPath string
}

type LoreFileDirtyMoveArgsFFI struct {
	/* Original path of file */
	FromPath LoreString
	/* New path of file */
	ToPath LoreString
}

func NewLoreFileDirtyMoveArgs(opts LoreFileDirtyMoveArgs) (LoreFileDirtyMoveArgsFFI, func()) {
	valFromPath, cleanupFromPath := NewLoreString(opts.FromPath)
	valToPath, cleanupToPath := NewLoreString(opts.ToPath)

	cleanup := func() {
		cleanupFromPath()
		cleanupToPath()
	}

	return LoreFileDirtyMoveArgsFFI{
		FromPath: valFromPath,
		ToPath:   valToPath,
	}, cleanup
}

type LoreFileDirtyCopyArgs struct {
	/* Source path of file */
	FromPath string
	/* Destination path of copy */
	ToPath string
}

type LoreFileDirtyCopyArgsFFI struct {
	/* Source path of file */
	FromPath LoreString
	/* Destination path of copy */
	ToPath LoreString
}

func NewLoreFileDirtyCopyArgs(opts LoreFileDirtyCopyArgs) (LoreFileDirtyCopyArgsFFI, func()) {
	valFromPath, cleanupFromPath := NewLoreString(opts.FromPath)
	valToPath, cleanupToPath := NewLoreString(opts.ToPath)

	cleanup := func() {
		cleanupFromPath()
		cleanupToPath()
	}

	return LoreFileDirtyCopyArgsFFI{
		FromPath: valFromPath,
		ToPath:   valToPath,
	}, cleanup
}

type LoreFileUnstageArgs struct {
	/* An array of paths */
	Paths []string
}

type LoreFileUnstageArgsFFI struct {
	/* An array of paths */
	Paths LoreStringArrayFFI
}

func NewLoreFileUnstageArgs(opts LoreFileUnstageArgs) (LoreFileUnstageArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreFileUnstageArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreFileWriteArgs struct {
	/* Address of data to write; takes precedence over `path` when non-empty */
	Address string
	/* Repository path to the file; used when `address` is empty */
	Path string
	/* Revision of the file to write (used with `path`) */
	Revision string
	/* Destination filesystem path to write to */
	Output string
}

type LoreFileWriteArgsFFI struct {
	/* Address of data to write; takes precedence over `path` when non-empty */
	Address LoreString
	/* Repository path to the file; used when `address` is empty */
	Path LoreString
	/* Revision of the file to write (used with `path`) */
	Revision LoreString
	/* Destination filesystem path to write to */
	Output LoreString
}

func NewLoreFileWriteArgs(opts LoreFileWriteArgs) (LoreFileWriteArgsFFI, func()) {
	valAddress, cleanupAddress := NewLoreString(opts.Address)
	valPath, cleanupPath := NewLoreString(opts.Path)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valOutput, cleanupOutput := NewLoreString(opts.Output)

	cleanup := func() {
		cleanupAddress()
		cleanupPath()
		cleanupRevision()
		cleanupOutput()
	}

	return LoreFileWriteArgsFFI{
		Address:  valAddress,
		Path:     valPath,
		Revision: valRevision,
		Output:   valOutput,
	}, cleanup
}

type LoreFileObliterateArgs struct {
	/* Address of data to obliterate; takes precedence over `path` when non-empty */
	Address string
	/* Repository path to obliterate; used when `address` is empty */
	Path string
}

type LoreFileObliterateArgsFFI struct {
	/* Address of data to obliterate; takes precedence over `path` when non-empty */
	Address LoreString
	/* Repository path to obliterate; used when `address` is empty */
	Path LoreString
}

func NewLoreFileObliterateArgs(opts LoreFileObliterateArgs) (LoreFileObliterateArgsFFI, func()) {
	valAddress, cleanupAddress := NewLoreString(opts.Address)
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupAddress()
		cleanupPath()
	}

	return LoreFileObliterateArgsFFI{
		Address: valAddress,
		Path:    valPath,
	}, cleanup
}

type LoreFileDumpArgs struct {
	/* Address of data to dump; takes precedence over `path` when non-empty */
	Address string
	/* Repository path to dump; used when `address` is empty */
	Path string
}

type LoreFileDumpArgsFFI struct {
	/* Address of data to dump; takes precedence over `path` when non-empty */
	Address LoreString
	/* Repository path to dump; used when `address` is empty */
	Path LoreString
}

func NewLoreFileDumpArgs(opts LoreFileDumpArgs) (LoreFileDumpArgsFFI, func()) {
	valAddress, cleanupAddress := NewLoreString(opts.Address)
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupAddress()
		cleanupPath()
	}

	return LoreFileDumpArgsFFI{
		Address: valAddress,
		Path:    valPath,
	}, cleanup
}

type LoreFileDependencyAddArgs struct {
	/* Source file paths that will have dependencies added. */
	Paths []string
	/* Dependency target file paths (flat array). */
	Dependencies []string
	/* Tags to apply to the added dependencies (flat array). */
	Tags []string
	/* Number of dependencies per source file path. */
	DepCounts LoreUint32Array
	/* Number of tags per dependency entry. */
	TagCounts LoreUint32Array
	/* Skip cycle detection. */
	Force bool
}

type LoreFileDependencyAddArgsFFI struct {
	/* Source file paths that will have dependencies added. */
	Paths LoreStringArrayFFI
	/* Dependency target file paths (flat array). */
	Dependencies LoreStringArrayFFI
	/* Tags to apply to the added dependencies (flat array). */
	Tags LoreStringArrayFFI
	/* Number of dependencies per source file path. */
	DepCounts LoreUint32ArrayFFI
	/* Number of tags per dependency entry. */
	TagCounts LoreUint32ArrayFFI
	/* Skip cycle detection. */
	Force uint8
}

func NewLoreFileDependencyAddArgs(opts LoreFileDependencyAddArgs) (LoreFileDependencyAddArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valDependencies, cleanupDependencies := NewLoreStringArray(opts.Dependencies)
	valTags, cleanupTags := NewLoreStringArray(opts.Tags)
	valDepCounts, cleanupDepCounts := NewLoreUint32Array(opts.DepCounts)
	valTagCounts, cleanupTagCounts := NewLoreUint32Array(opts.TagCounts)
	valForce, cleanupForce := Newuint8(opts.Force)

	cleanup := func() {
		cleanupPaths()
		cleanupDependencies()
		cleanupTags()
		cleanupDepCounts()
		cleanupTagCounts()
		cleanupForce()
	}

	return LoreFileDependencyAddArgsFFI{
		Paths:        valPaths,
		Dependencies: valDependencies,
		Tags:         valTags,
		DepCounts:    valDepCounts,
		TagCounts:    valTagCounts,
		Force:        valForce,
	}, cleanup
}

type LoreFileDependencyRemoveArgs struct {
	/* Source file paths to remove dependencies from. */
	Paths []string
	/* Dependency target paths to remove (flat array). */
	Dependencies []string
	/* Tags to remove. */
	Tags []string
	/* Number of dependencies per source file. */
	DepCounts LoreUint32Array
	/* Number of tags per dependency entry. */
	TagCounts LoreUint32Array
}

type LoreFileDependencyRemoveArgsFFI struct {
	/* Source file paths to remove dependencies from. */
	Paths LoreStringArrayFFI
	/* Dependency target paths to remove (flat array). */
	Dependencies LoreStringArrayFFI
	/* Tags to remove. */
	Tags LoreStringArrayFFI
	/* Number of dependencies per source file. */
	DepCounts LoreUint32ArrayFFI
	/* Number of tags per dependency entry. */
	TagCounts LoreUint32ArrayFFI
}

func NewLoreFileDependencyRemoveArgs(opts LoreFileDependencyRemoveArgs) (LoreFileDependencyRemoveArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valDependencies, cleanupDependencies := NewLoreStringArray(opts.Dependencies)
	valTags, cleanupTags := NewLoreStringArray(opts.Tags)
	valDepCounts, cleanupDepCounts := NewLoreUint32Array(opts.DepCounts)
	valTagCounts, cleanupTagCounts := NewLoreUint32Array(opts.TagCounts)

	cleanup := func() {
		cleanupPaths()
		cleanupDependencies()
		cleanupTags()
		cleanupDepCounts()
		cleanupTagCounts()
	}

	return LoreFileDependencyRemoveArgsFFI{
		Paths:        valPaths,
		Dependencies: valDependencies,
		Tags:         valTags,
		DepCounts:    valDepCounts,
		TagCounts:    valTagCounts,
	}, cleanup
}

type LoreFileDependencyListArgs struct {
	/* Files to query. */
	Paths []string
	/* Revision to query at. */
	Revision string
	/* Follow transitive dependencies recursively. */
	Recursive bool
	/* Return dependents instead of dependencies. */
	Reverse bool
	/* Filter results by tags. */
	Tags []string
	/* Maximum recursion depth (0 = unlimited). */
	DepthLimit uint32
}

type LoreFileDependencyListArgsFFI struct {
	/* Files to query. */
	Paths LoreStringArrayFFI
	/* Revision to query at. */
	Revision LoreString
	/* Follow transitive dependencies recursively. */
	Recursive uint8
	/* Return dependents instead of dependencies. */
	Reverse uint8
	/* Filter results by tags. */
	Tags LoreStringArrayFFI
	/* Maximum recursion depth (0 = unlimited). */
	DepthLimit uint32
}

func NewLoreFileDependencyListArgs(opts LoreFileDependencyListArgs) (LoreFileDependencyListArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valRecursive, cleanupRecursive := Newuint8(opts.Recursive)
	valReverse, cleanupReverse := Newuint8(opts.Reverse)
	valTags, cleanupTags := NewLoreStringArray(opts.Tags)

	cleanup := func() {
		cleanupPaths()
		cleanupRevision()
		cleanupRecursive()
		cleanupReverse()
		cleanupTags()
	}

	return LoreFileDependencyListArgsFFI{
		Paths:      valPaths,
		Revision:   valRevision,
		Recursive:  valRecursive,
		Reverse:    valReverse,
		Tags:       valTags,
		DepthLimit: opts.DepthLimit,
	}, cleanup
}

type LoreLockFileAcquireArgs struct {
	/* Paths to acquire locks on */
	Paths []string
	/* Branch the locks are acquired on */
	Branch string
}

type LoreLockFileAcquireArgsFFI struct {
	/* Paths to acquire locks on */
	Paths LoreStringArrayFFI
	/* Branch the locks are acquired on */
	Branch LoreString
}

func NewLoreLockFileAcquireArgs(opts LoreLockFileAcquireArgs) (LoreLockFileAcquireArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupPaths()
		cleanupBranch()
	}

	return LoreLockFileAcquireArgsFFI{
		Paths:  valPaths,
		Branch: valBranch,
	}, cleanup
}

type LoreLockFileStatusArgs struct {
	/* Paths to get the lock status of */
	Paths []string
	/* Branch the locks were acquired on */
	Branch string
}

type LoreLockFileStatusArgsFFI struct {
	/* Paths to get the lock status of */
	Paths LoreStringArrayFFI
	/* Branch the locks were acquired on */
	Branch LoreString
}

func NewLoreLockFileStatusArgs(opts LoreLockFileStatusArgs) (LoreLockFileStatusArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)

	cleanup := func() {
		cleanupPaths()
		cleanupBranch()
	}

	return LoreLockFileStatusArgsFFI{
		Paths:  valPaths,
		Branch: valBranch,
	}, cleanup
}

type LoreLockFileQueryArgs struct {
	/* Branch to query locks on; empty queries every branch, or the current branch where `path`
	is given */
	Branch string
	/* Owner filter; empty matches any owner. Can't be combined with `path` */
	Owner string
	/* Path filter; empty matches any path. Can't be combined with `owner` */
	Path string
}

type LoreLockFileQueryArgsFFI struct {
	/* Branch to query locks on; empty queries every branch, or the current branch where `path`
	is given */
	Branch LoreString
	/* Owner filter; empty matches any owner. Can't be combined with `path` */
	Owner LoreString
	/* Path filter; empty matches any path. Can't be combined with `owner` */
	Path LoreString
}

func NewLoreLockFileQueryArgs(opts LoreLockFileQueryArgs) (LoreLockFileQueryArgsFFI, func()) {
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valOwner, cleanupOwner := NewLoreString(opts.Owner)
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupBranch()
		cleanupOwner()
		cleanupPath()
	}

	return LoreLockFileQueryArgsFFI{
		Branch: valBranch,
		Owner:  valOwner,
		Path:   valPath,
	}, cleanup
}

type LoreLockFileReleaseArgs struct {
	/* Paths to release locks on */
	Paths []string
	/* Branch the locks were acquired on */
	Branch string
	/* Owner of the lock */
	Owner string
	/* Owner id of the lock */
	OwnerId string
}

type LoreLockFileReleaseArgsFFI struct {
	/* Paths to release locks on */
	Paths LoreStringArrayFFI
	/* Branch the locks were acquired on */
	Branch LoreString
	/* Owner of the lock */
	Owner LoreString
	/* Owner id of the lock */
	OwnerId LoreString
}

func NewLoreLockFileReleaseArgs(opts LoreLockFileReleaseArgs) (LoreLockFileReleaseArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valOwner, cleanupOwner := NewLoreString(opts.Owner)
	valOwnerId, cleanupOwnerId := NewLoreString(opts.OwnerId)

	cleanup := func() {
		cleanupPaths()
		cleanupBranch()
		cleanupOwner()
		cleanupOwnerId()
	}

	return LoreLockFileReleaseArgsFFI{
		Paths:   valPaths,
		Branch:  valBranch,
		Owner:   valOwner,
		OwnerId: valOwnerId,
	}, cleanup
}

type LoreScopeCreateArgs struct {
	/* Name of the scope */
	Name string
	/* ID of the scope, empty for a new ID. An archived scope's ID restores the scope under the
	name */
	Id string
}

type LoreScopeCreateArgsFFI struct {
	/* Name of the scope */
	Name LoreString
	/* ID of the scope, empty for a new ID. An archived scope's ID restores the scope under the
	name */
	Id LoreString
}

func NewLoreScopeCreateArgs(opts LoreScopeCreateArgs) (LoreScopeCreateArgsFFI, func()) {
	valName, cleanupName := NewLoreString(opts.Name)
	valId, cleanupId := NewLoreString(opts.Id)

	cleanup := func() {
		cleanupName()
		cleanupId()
	}

	return LoreScopeCreateArgsFFI{
		Name: valName,
		Id:   valId,
	}, cleanup
}

type LoreScopeInfoArgs struct {
	/* ID of the scope, which names an archived scope too, or name of a live scope */
	Scope string
}

type LoreScopeInfoArgsFFI struct {
	/* ID of the scope, which names an archived scope too, or name of a live scope */
	Scope LoreString
}

func NewLoreScopeInfoArgs(opts LoreScopeInfoArgs) (LoreScopeInfoArgsFFI, func()) {
	valScope, cleanupScope := NewLoreString(opts.Scope)

	cleanup := func() {
		cleanupScope()
	}

	return LoreScopeInfoArgsFFI{
		Scope: valScope,
	}, cleanup
}

type LoreScopeRenameArgs struct {
	/* ID of the scope */
	Id string
	/* New name of the scope */
	Name string
}

type LoreScopeRenameArgsFFI struct {
	/* ID of the scope */
	Id LoreString
	/* New name of the scope */
	Name LoreString
}

func NewLoreScopeRenameArgs(opts LoreScopeRenameArgs) (LoreScopeRenameArgsFFI, func()) {
	valId, cleanupId := NewLoreString(opts.Id)
	valName, cleanupName := NewLoreString(opts.Name)

	cleanup := func() {
		cleanupId()
		cleanupName()
	}

	return LoreScopeRenameArgsFFI{
		Id:   valId,
		Name: valName,
	}, cleanup
}

type LoreScopeArchiveArgs struct {
	/* ID of the scope */
	Id string
}

type LoreScopeArchiveArgsFFI struct {
	/* ID of the scope */
	Id LoreString
}

func NewLoreScopeArchiveArgs(opts LoreScopeArchiveArgs) (LoreScopeArchiveArgsFFI, func()) {
	valId, cleanupId := NewLoreString(opts.Id)

	cleanup := func() {
		cleanupId()
	}

	return LoreScopeArchiveArgsFFI{
		Id: valId,
	}, cleanup
}

type LoreLinkAddArgs struct {
	/* Name, ID or URL of a repository on this repository's remote */
	Link string
	/* Path within this repository where the link is added */
	LinkPath string
	/* Source path within the linked repository; `/` or `\` means the root */
	SourcePath string
	/* Branch or revision to set the link pin at */
	Pin string
	/* Disable automatic branch creation in the linked repository */
	DisableBranching bool
}

type LoreLinkAddArgsFFI struct {
	/* Name, ID or URL of a repository on this repository's remote */
	Link LoreString
	/* Path within this repository where the link is added */
	LinkPath LoreString
	/* Source path within the linked repository; `/` or `\` means the root */
	SourcePath LoreString
	/* Branch or revision to set the link pin at */
	Pin LoreString
	/* Disable automatic branch creation in the linked repository */
	DisableBranching uint8
}

func NewLoreLinkAddArgs(opts LoreLinkAddArgs) (LoreLinkAddArgsFFI, func()) {
	valLink, cleanupLink := NewLoreString(opts.Link)
	valLinkPath, cleanupLinkPath := NewLoreString(opts.LinkPath)
	valSourcePath, cleanupSourcePath := NewLoreString(opts.SourcePath)
	valPin, cleanupPin := NewLoreString(opts.Pin)
	valDisableBranching, cleanupDisableBranching := Newuint8(opts.DisableBranching)

	cleanup := func() {
		cleanupLink()
		cleanupLinkPath()
		cleanupSourcePath()
		cleanupPin()
		cleanupDisableBranching()
	}

	return LoreLinkAddArgsFFI{
		Link:             valLink,
		LinkPath:         valLinkPath,
		SourcePath:       valSourcePath,
		Pin:              valPin,
		DisableBranching: valDisableBranching,
	}, cleanup
}

type LoreLinkRemoveArgs struct {
	/* Path within this repository where the link is removed */
	LinkPath string
}

type LoreLinkRemoveArgsFFI struct {
	/* Path within this repository where the link is removed */
	LinkPath LoreString
}

func NewLoreLinkRemoveArgs(opts LoreLinkRemoveArgs) (LoreLinkRemoveArgsFFI, func()) {
	valLinkPath, cleanupLinkPath := NewLoreString(opts.LinkPath)

	cleanup := func() {
		cleanupLinkPath()
	}

	return LoreLinkRemoveArgsFFI{
		LinkPath: valLinkPath,
	}, cleanup
}

type LoreLinkInfoArgs struct {
	/* Path within this repository of the link to describe */
	LinkPath string
}

type LoreLinkInfoArgsFFI struct {
	/* Path within this repository of the link to describe */
	LinkPath LoreString
}

func NewLoreLinkInfoArgs(opts LoreLinkInfoArgs) (LoreLinkInfoArgsFFI, func()) {
	valLinkPath, cleanupLinkPath := NewLoreString(opts.LinkPath)

	cleanup := func() {
		cleanupLinkPath()
	}

	return LoreLinkInfoArgsFFI{
		LinkPath: valLinkPath,
	}, cleanup
}

type LoreLinkListArgs struct {
	Unused int
}

type LoreLinkListArgsFFI struct {
	Unused int
}

func NewLoreLinkListArgs(opts LoreLinkListArgs) (LoreLinkListArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreLinkListArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreLinkListStagedArgs struct {
	Unused int
}

type LoreLinkListStagedArgsFFI struct {
	Unused int
}

func NewLoreLinkListStagedArgs(opts LoreLinkListStagedArgs) (LoreLinkListStagedArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreLinkListStagedArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreLinkUpdateArgs struct {
	/* Path within this repository of the link to update */
	LinkPath string
	/* Branch or specific revision to pin the link to */
	Pin string
}

type LoreLinkUpdateArgsFFI struct {
	/* Path within this repository of the link to update */
	LinkPath LoreString
	/* Branch or specific revision to pin the link to */
	Pin LoreString
}

func NewLoreLinkUpdateArgs(opts LoreLinkUpdateArgs) (LoreLinkUpdateArgsFFI, func()) {
	valLinkPath, cleanupLinkPath := NewLoreString(opts.LinkPath)
	valPin, cleanupPin := NewLoreString(opts.Pin)

	cleanup := func() {
		cleanupLinkPath()
		cleanupPin()
	}

	return LoreLinkUpdateArgsFFI{
		LinkPath: valLinkPath,
		Pin:      valPin,
	}, cleanup
}

type LoreRepositoryCloneArgs struct {
	/* URL to the repository */
	RepositoryUrl string
	/* [Optional] Revision to clone */
	Revision string
	/* [Optional] Client side view filter to use */
	View string
	/* Clone without any files */
	Bare bool
	/* Use direct file write: on Windows, write files past the file cache. A clone writes every
	file at its own path either way */
	DirectFileWrite bool
	/* Which VFS to use, if any */
	Vfs LoreVfsType
	/* (Optional) Layer module */
	Layer string
	/* (Optional) Layer metadata key to link revisions with */
	LayerMetadata string
	/* (Optional) Access recording whose paths a virtual clone warms in the background: one
	repository-relative path per line, a directory ending with `/`, `/` for the root. A
	relative file path resolves against the caller's working directory. */
	Prefetch string
	/* Whether to use the shared store instead of a local immutable store. Zero-initialized
	(`LORE_SHARED_STORE_MODE_INHERIT`) follows the machine's global setting, except where `vfs`
	is a virtual one, which always uses a shared store and refuses
	`LORE_SHARED_STORE_MODE_DISABLED` with `InvalidArguments`. */
	UseSharedStore LoreSharedStoreMode
	/* [Optional] Path to use for the shared store, an empty string means to use the default */
	SharedStorePath string
	/* Clone without local repository tracking (memory-only stores) */
	NoTracking bool
	/* Root files for dependency-based selective clone. A root file inside a link is skipped, and
	error code 9 (not supported) is returned when every root file is. */
	RootFiles []string
	/* Tags to filter dependencies by during resolution */
	DependencyTags []string
	/* Follow transitive dependencies recursively */
	DependencyRecursive bool
	/* Maximum dependency traversal depth. 0 means unlimited. */
	DependencyDepthLimit uint32
	/* Fragments the new instance's store holds before eviction removes some; 0 uses the default
	of 2000000. The periodic eviction pass treats a value below 1048576 as 1048576. Ignored, with
	a warning, where the instance uses a shared store, whose limits are set in its
	`shared_store.toml`, and where `no_tracking`, or the `in_memory` of `lore_global_args_t`, is
	set */
	MaxCapacity uint64
	/* Bytes the new instance's store holds before compaction reclaims space; 0 uses the default of
	10 GiB. Ignored, with a warning, where the instance uses a shared store, whose limits are set
	in its `shared_store.toml`, and where `no_tracking`, or the `in_memory` of
	`lore_global_args_t`, is set */
	MaxSize uint64
}

type LoreRepositoryCloneArgsFFI struct {
	/* URL to the repository */
	RepositoryUrl LoreString
	/* [Optional] Revision to clone */
	Revision LoreString
	/* [Optional] Client side view filter to use */
	View LoreString
	/* Clone without any files */
	Bare uint8
	/* Use direct file write: on Windows, write files past the file cache. A clone writes every
	file at its own path either way */
	DirectFileWrite uint8
	/* Which VFS to use, if any */
	Vfs LoreVfsType
	/* (Optional) Layer module */
	Layer LoreString
	/* (Optional) Layer metadata key to link revisions with */
	LayerMetadata LoreString
	/* (Optional) Access recording whose paths a virtual clone warms in the background: one
	repository-relative path per line, a directory ending with `/`, `/` for the root. A
	relative file path resolves against the caller's working directory. */
	Prefetch LoreString
	/* Whether to use the shared store instead of a local immutable store. Zero-initialized
	(`LORE_SHARED_STORE_MODE_INHERIT`) follows the machine's global setting, except where `vfs`
	is a virtual one, which always uses a shared store and refuses
	`LORE_SHARED_STORE_MODE_DISABLED` with `InvalidArguments`. */
	UseSharedStore LoreSharedStoreMode
	/* [Optional] Path to use for the shared store, an empty string means to use the default */
	SharedStorePath LoreString
	/* Clone without local repository tracking (memory-only stores) */
	NoTracking uint8
	/* Root files for dependency-based selective clone. A root file inside a link is skipped, and
	error code 9 (not supported) is returned when every root file is. */
	RootFiles LoreStringArrayFFI
	/* Tags to filter dependencies by during resolution */
	DependencyTags LoreStringArrayFFI
	/* Follow transitive dependencies recursively */
	DependencyRecursive uint8
	/* Maximum dependency traversal depth. 0 means unlimited. */
	DependencyDepthLimit uint32
	/* Fragments the new instance's store holds before eviction removes some; 0 uses the default
	of 2000000. The periodic eviction pass treats a value below 1048576 as 1048576. Ignored, with
	a warning, where the instance uses a shared store, whose limits are set in its
	`shared_store.toml`, and where `no_tracking`, or the `in_memory` of `lore_global_args_t`, is
	set */
	MaxCapacity uint64
	/* Bytes the new instance's store holds before compaction reclaims space; 0 uses the default of
	10 GiB. Ignored, with a warning, where the instance uses a shared store, whose limits are set
	in its `shared_store.toml`, and where `no_tracking`, or the `in_memory` of
	`lore_global_args_t`, is set */
	MaxSize uint64
}

func NewLoreRepositoryCloneArgs(opts LoreRepositoryCloneArgs) (LoreRepositoryCloneArgsFFI, func()) {
	valRepositoryUrl, cleanupRepositoryUrl := NewLoreString(opts.RepositoryUrl)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valView, cleanupView := NewLoreString(opts.View)
	valBare, cleanupBare := Newuint8(opts.Bare)
	valDirectFileWrite, cleanupDirectFileWrite := Newuint8(opts.DirectFileWrite)
	valLayer, cleanupLayer := NewLoreString(opts.Layer)
	valLayerMetadata, cleanupLayerMetadata := NewLoreString(opts.LayerMetadata)
	valPrefetch, cleanupPrefetch := NewLoreString(opts.Prefetch)
	valSharedStorePath, cleanupSharedStorePath := NewLoreString(opts.SharedStorePath)
	valNoTracking, cleanupNoTracking := Newuint8(opts.NoTracking)
	valRootFiles, cleanupRootFiles := NewLoreStringArray(opts.RootFiles)
	valDependencyTags, cleanupDependencyTags := NewLoreStringArray(opts.DependencyTags)
	valDependencyRecursive, cleanupDependencyRecursive := Newuint8(opts.DependencyRecursive)

	cleanup := func() {
		cleanupRepositoryUrl()
		cleanupRevision()
		cleanupView()
		cleanupBare()
		cleanupDirectFileWrite()
		cleanupLayer()
		cleanupLayerMetadata()
		cleanupPrefetch()
		cleanupSharedStorePath()
		cleanupNoTracking()
		cleanupRootFiles()
		cleanupDependencyTags()
		cleanupDependencyRecursive()
	}

	return LoreRepositoryCloneArgsFFI{
		RepositoryUrl:        valRepositoryUrl,
		Revision:             valRevision,
		View:                 valView,
		Bare:                 valBare,
		DirectFileWrite:      valDirectFileWrite,
		Vfs:                  opts.Vfs,
		Layer:                valLayer,
		LayerMetadata:        valLayerMetadata,
		Prefetch:             valPrefetch,
		UseSharedStore:       opts.UseSharedStore,
		SharedStorePath:      valSharedStorePath,
		NoTracking:           valNoTracking,
		RootFiles:            valRootFiles,
		DependencyTags:       valDependencyTags,
		DependencyRecursive:  valDependencyRecursive,
		DependencyDepthLimit: opts.DependencyDepthLimit,
		MaxCapacity:          opts.MaxCapacity,
		MaxSize:              opts.MaxSize,
	}, cleanup
}

type LoreRepositoryInfoArgs struct {
	/* URL of the remote repository to query */
	RepositoryUrl string
}

type LoreRepositoryInfoArgsFFI struct {
	/* URL of the remote repository to query */
	RepositoryUrl LoreString
}

func NewLoreRepositoryInfoArgs(opts LoreRepositoryInfoArgs) (LoreRepositoryInfoArgsFFI, func()) {
	valRepositoryUrl, cleanupRepositoryUrl := NewLoreString(opts.RepositoryUrl)

	cleanup := func() {
		cleanupRepositoryUrl()
	}

	return LoreRepositoryInfoArgsFFI{
		RepositoryUrl: valRepositoryUrl,
	}, cleanup
}

type LoreRepositoryDumpArgs struct {
	/* Revision to dump; empty string uses the current revision */
	Revision string
	/* Repository-relative path to start dumping from; empty dumps the root */
	Path string
	/* Maximum tree traversal depth */
	MaxDepth uintptr
}

type LoreRepositoryDumpArgsFFI struct {
	/* Revision to dump; empty string uses the current revision */
	Revision LoreString
	/* Repository-relative path to start dumping from; empty dumps the root */
	Path LoreString
	/* Maximum tree traversal depth */
	MaxDepth uintptr
}

func NewLoreRepositoryDumpArgs(opts LoreRepositoryDumpArgs) (LoreRepositoryDumpArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupRevision()
		cleanupPath()
	}

	return LoreRepositoryDumpArgsFFI{
		Revision: valRevision,
		Path:     valPath,
		MaxDepth: opts.MaxDepth,
	}, cleanup
}

type LoreRepositoryCreateArgs struct {
	/* URL to the repository. Treated as the repository name instead when the call is
	offline or local, where an empty value names it after the directory it is
	created in. A URL naming no host is an error otherwise. */
	RepositoryUrl string
	/* Optional repository description */
	Description string
	/* Optional repository ID, set to empty string to generate a new ID */
	Id string
	/* Which VFS to use, if any */
	Vfs LoreVfsType
	/* Whether to use the shared store instead of a local immutable store. Zero-initialized
	(`LORE_SHARED_STORE_MODE_INHERIT`) follows the machine's global setting, except where `vfs`
	is a virtual one, which always uses a shared store and refuses
	`LORE_SHARED_STORE_MODE_DISABLED` with `InvalidArguments`. */
	UseSharedStore LoreSharedStoreMode
	/* [Optional] Path to use for the shared store, an empty string means to use the default */
	SharedStorePath string
}

type LoreRepositoryCreateArgsFFI struct {
	/* URL to the repository. Treated as the repository name instead when the call is
	offline or local, where an empty value names it after the directory it is
	created in. A URL naming no host is an error otherwise. */
	RepositoryUrl LoreString
	/* Optional repository description */
	Description LoreString
	/* Optional repository ID, set to empty string to generate a new ID */
	Id LoreString
	/* Which VFS to use, if any */
	Vfs LoreVfsType
	/* Whether to use the shared store instead of a local immutable store. Zero-initialized
	(`LORE_SHARED_STORE_MODE_INHERIT`) follows the machine's global setting, except where `vfs`
	is a virtual one, which always uses a shared store and refuses
	`LORE_SHARED_STORE_MODE_DISABLED` with `InvalidArguments`. */
	UseSharedStore LoreSharedStoreMode
	/* [Optional] Path to use for the shared store, an empty string means to use the default */
	SharedStorePath LoreString
}

func NewLoreRepositoryCreateArgs(opts LoreRepositoryCreateArgs) (LoreRepositoryCreateArgsFFI, func()) {
	valRepositoryUrl, cleanupRepositoryUrl := NewLoreString(opts.RepositoryUrl)
	valDescription, cleanupDescription := NewLoreString(opts.Description)
	valId, cleanupId := NewLoreString(opts.Id)
	valSharedStorePath, cleanupSharedStorePath := NewLoreString(opts.SharedStorePath)

	cleanup := func() {
		cleanupRepositoryUrl()
		cleanupDescription()
		cleanupId()
		cleanupSharedStorePath()
	}

	return LoreRepositoryCreateArgsFFI{
		RepositoryUrl:   valRepositoryUrl,
		Description:     valDescription,
		Id:              valId,
		Vfs:             opts.Vfs,
		UseSharedStore:  opts.UseSharedStore,
		SharedStorePath: valSharedStorePath,
	}, cleanup
}

type LoreRepositoryDeleteArgs struct {
	/* URL of the remote repository to delete, or a name or ID resolved against the remote of
	the repository at `repository_path` */
	RepositoryUrl string
}

type LoreRepositoryDeleteArgsFFI struct {
	/* URL of the remote repository to delete, or a name or ID resolved against the remote of
	the repository at `repository_path` */
	RepositoryUrl LoreString
}

func NewLoreRepositoryDeleteArgs(opts LoreRepositoryDeleteArgs) (LoreRepositoryDeleteArgsFFI, func()) {
	valRepositoryUrl, cleanupRepositoryUrl := NewLoreString(opts.RepositoryUrl)

	cleanup := func() {
		cleanupRepositoryUrl()
	}

	return LoreRepositoryDeleteArgsFFI{
		RepositoryUrl: valRepositoryUrl,
	}, cleanup
}

type LoreRepositoryRenameArgs struct {
	/* URL of the remote repository to rename, or a name or ID resolved against the remote of
	the repository at `repository_path`. Empty renames the repository of the instance at
	`repository_path`. */
	RepositoryUrl string
	/* The new name of the repository. */
	Name string
}

type LoreRepositoryRenameArgsFFI struct {
	/* URL of the remote repository to rename, or a name or ID resolved against the remote of
	the repository at `repository_path`. Empty renames the repository of the instance at
	`repository_path`. */
	RepositoryUrl LoreString
	/* The new name of the repository. */
	Name LoreString
}

func NewLoreRepositoryRenameArgs(opts LoreRepositoryRenameArgs) (LoreRepositoryRenameArgsFFI, func()) {
	valRepositoryUrl, cleanupRepositoryUrl := NewLoreString(opts.RepositoryUrl)
	valName, cleanupName := NewLoreString(opts.Name)

	cleanup := func() {
		cleanupRepositoryUrl()
		cleanupName()
	}

	return LoreRepositoryRenameArgsFFI{
		RepositoryUrl: valRepositoryUrl,
		Name:          valName,
	}, cleanup
}

type LoreRepositoryFlushArgs struct {
	Unused int
}

type LoreRepositoryFlushArgsFFI struct {
	Unused int
}

func NewLoreRepositoryFlushArgs(opts LoreRepositoryFlushArgs) (LoreRepositoryFlushArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryFlushArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryGcArgs struct {
	Unused int
}

type LoreRepositoryGcArgsFFI struct {
	Unused int
}

func NewLoreRepositoryGcArgs(opts LoreRepositoryGcArgs) (LoreRepositoryGcArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryGcArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryReleaseArgs struct {
	Unused int
}

type LoreRepositoryReleaseArgsFFI struct {
	Unused int
}

func NewLoreRepositoryReleaseArgs(opts LoreRepositoryReleaseArgs) (LoreRepositoryReleaseArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryReleaseArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreLayerAddArgs struct {
	/* Path in the current repository where the layer should be placed */
	TargetPath string
	/* Repository to add as a layer */
	SourceRepository string
	/* Path in the layer repository where the layer should start */
	SourcePath string
	/* Metadata key to use to match revisions */
	Metadata string
}

type LoreLayerAddArgsFFI struct {
	/* Path in the current repository where the layer should be placed */
	TargetPath LoreString
	/* Repository to add as a layer */
	SourceRepository LoreString
	/* Path in the layer repository where the layer should start */
	SourcePath LoreString
	/* Metadata key to use to match revisions */
	Metadata LoreString
}

func NewLoreLayerAddArgs(opts LoreLayerAddArgs) (LoreLayerAddArgsFFI, func()) {
	valTargetPath, cleanupTargetPath := NewLoreString(opts.TargetPath)
	valSourceRepository, cleanupSourceRepository := NewLoreString(opts.SourceRepository)
	valSourcePath, cleanupSourcePath := NewLoreString(opts.SourcePath)
	valMetadata, cleanupMetadata := NewLoreString(opts.Metadata)

	cleanup := func() {
		cleanupTargetPath()
		cleanupSourceRepository()
		cleanupSourcePath()
		cleanupMetadata()
	}

	return LoreLayerAddArgsFFI{
		TargetPath:       valTargetPath,
		SourceRepository: valSourceRepository,
		SourcePath:       valSourcePath,
		Metadata:         valMetadata,
	}, cleanup
}

type LoreLayerRemoveArgs struct {
	/* Path in the current repository where the layer is placed */
	TargetPath string
	/* Repository added as a layer at the given path */
	SourceRepository string
	/* Remove all untracked files and directories inside the layer mount */
	Purge bool
}

type LoreLayerRemoveArgsFFI struct {
	/* Path in the current repository where the layer is placed */
	TargetPath LoreString
	/* Repository added as a layer at the given path */
	SourceRepository LoreString
	/* Remove all untracked files and directories inside the layer mount */
	Purge uint8
}

func NewLoreLayerRemoveArgs(opts LoreLayerRemoveArgs) (LoreLayerRemoveArgsFFI, func()) {
	valTargetPath, cleanupTargetPath := NewLoreString(opts.TargetPath)
	valSourceRepository, cleanupSourceRepository := NewLoreString(opts.SourceRepository)
	valPurge, cleanupPurge := Newuint8(opts.Purge)

	cleanup := func() {
		cleanupTargetPath()
		cleanupSourceRepository()
		cleanupPurge()
	}

	return LoreLayerRemoveArgsFFI{
		TargetPath:       valTargetPath,
		SourceRepository: valSourceRepository,
		Purge:            valPurge,
	}, cleanup
}

type LoreLayerListArgs struct {
	Unused int
}

type LoreLayerListArgsFFI struct {
	Unused int
}

func NewLoreLayerListArgs(opts LoreLayerListArgs) (LoreLayerListArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreLayerListArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryListArgs struct {
	/* Remote URL to list repositories from */
	Url string
}

type LoreRepositoryListArgsFFI struct {
	/* Remote URL to list repositories from */
	Url LoreString
}

func NewLoreRepositoryListArgs(opts LoreRepositoryListArgs) (LoreRepositoryListArgsFFI, func()) {
	valUrl, cleanupUrl := NewLoreString(opts.Url)

	cleanup := func() {
		cleanupUrl()
	}

	return LoreRepositoryListArgsFFI{
		Url: valUrl,
	}, cleanup
}

type LoreRepositoryStatusArgs struct {
	/* Include staged state in the report */
	Staged bool
	/* Reconcile against the filesystem and refresh dirty tracking.

	By default, status reports the currently tracked state: the
	staged revision (if any) plus any files and directories already
	marked dirty. No filesystem reads are performed beyond the existing
	dirty flags — clean or unmarked files on disk are not inspected even
	if they differ from the current revision.

	When enabled, the filesystem is walked under each requested path, every
	file is reconciled against the current revision, and dirty flags are
	set or cleared accordingly. The refreshed flags are persisted in the
	staged state so subsequent operations (commit, stage, status) see an
	accurate picture without rescanning. */
	Scan bool
	/* Verify dirty flags against the filesystem without a full scan.

	When enabled, files already marked dirty are re-examined individually: a
	dirty file whose on-disk content matches its tracked node (same size,
	and same content when the modification time differs) has its dirty flag
	cleared and is omitted from the report, unless it is also staged.
	Structural dirty actions (add/move/copy/delete) are always reported.
	The refreshed flags are persisted in the staged state. */
	CheckDirty bool
	/* Reset the tracked state before computing status */
	Reset bool
	/* Include the sync point in the report */
	SyncPoint bool
	/* Only emit revision info, skipping all diffs */
	RevisionOnly bool
	/* Count directories and files (view-filtered) in the staged state if
	present, otherwise the current revision */
	Count bool
	/* Repository-relative paths to limit the status check to; empty checks all */
	Paths []string
}

type LoreRepositoryStatusArgsFFI struct {
	/* Include staged state in the report */
	Staged uint8
	/* Reconcile against the filesystem and refresh dirty tracking.

	By default, status reports the currently tracked state: the
	staged revision (if any) plus any files and directories already
	marked dirty. No filesystem reads are performed beyond the existing
	dirty flags — clean or unmarked files on disk are not inspected even
	if they differ from the current revision.

	When enabled, the filesystem is walked under each requested path, every
	file is reconciled against the current revision, and dirty flags are
	set or cleared accordingly. The refreshed flags are persisted in the
	staged state so subsequent operations (commit, stage, status) see an
	accurate picture without rescanning. */
	Scan uint8
	/* Verify dirty flags against the filesystem without a full scan.

	When enabled, files already marked dirty are re-examined individually: a
	dirty file whose on-disk content matches its tracked node (same size,
	and same content when the modification time differs) has its dirty flag
	cleared and is omitted from the report, unless it is also staged.
	Structural dirty actions (add/move/copy/delete) are always reported.
	The refreshed flags are persisted in the staged state. */
	CheckDirty uint8
	/* Reset the tracked state before computing status */
	Reset uint8
	/* Include the sync point in the report */
	SyncPoint uint8
	/* Only emit revision info, skipping all diffs */
	RevisionOnly uint8
	/* Count directories and files (view-filtered) in the staged state if
	present, otherwise the current revision */
	Count uint8
	/* Repository-relative paths to limit the status check to; empty checks all */
	Paths LoreStringArrayFFI
}

func NewLoreRepositoryStatusArgs(opts LoreRepositoryStatusArgs) (LoreRepositoryStatusArgsFFI, func()) {
	valStaged, cleanupStaged := Newuint8(opts.Staged)
	valScan, cleanupScan := Newuint8(opts.Scan)
	valCheckDirty, cleanupCheckDirty := Newuint8(opts.CheckDirty)
	valReset, cleanupReset := Newuint8(opts.Reset)
	valSyncPoint, cleanupSyncPoint := Newuint8(opts.SyncPoint)
	valRevisionOnly, cleanupRevisionOnly := Newuint8(opts.RevisionOnly)
	valCount, cleanupCount := Newuint8(opts.Count)
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupStaged()
		cleanupScan()
		cleanupCheckDirty()
		cleanupReset()
		cleanupSyncPoint()
		cleanupRevisionOnly()
		cleanupCount()
		cleanupPaths()
	}

	return LoreRepositoryStatusArgsFFI{
		Staged:       valStaged,
		Scan:         valScan,
		CheckDirty:   valCheckDirty,
		Reset:        valReset,
		SyncPoint:    valSyncPoint,
		RevisionOnly: valRevisionOnly,
		Count:        valCount,
		Paths:        valPaths,
	}, cleanup
}

type LoreRepositoryStoreImmutableQueryArgs struct {
	/* Fragment address to query */
	Address string
	/* Recurse into and query subfragments */
	Recurse bool
}

type LoreRepositoryStoreImmutableQueryArgsFFI struct {
	/* Fragment address to query */
	Address LoreString
	/* Recurse into and query subfragments */
	Recurse uint8
}

func NewLoreRepositoryStoreImmutableQueryArgs(opts LoreRepositoryStoreImmutableQueryArgs) (LoreRepositoryStoreImmutableQueryArgsFFI, func()) {
	valAddress, cleanupAddress := NewLoreString(opts.Address)
	valRecurse, cleanupRecurse := Newuint8(opts.Recurse)

	cleanup := func() {
		cleanupAddress()
		cleanupRecurse()
	}

	return LoreRepositoryStoreImmutableQueryArgsFFI{
		Address: valAddress,
		Recurse: valRecurse,
	}, cleanup
}

type LoreRepositoryVerifyStateArgs struct {
	/* Repository-relative path to verify; empty verifies the whole repository */
	Path string
	/* Heal detected inconsistencies */
	Heal bool
}

type LoreRepositoryVerifyStateArgsFFI struct {
	/* Repository-relative path to verify; empty verifies the whole repository */
	Path LoreString
	/* Heal detected inconsistencies */
	Heal uint8
}

func NewLoreRepositoryVerifyStateArgs(opts LoreRepositoryVerifyStateArgs) (LoreRepositoryVerifyStateArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valHeal, cleanupHeal := Newuint8(opts.Heal)

	cleanup := func() {
		cleanupPath()
		cleanupHeal()
	}

	return LoreRepositoryVerifyStateArgsFFI{
		Path: valPath,
		Heal: valHeal,
	}, cleanup
}

type LoreRevisionCommitArgs struct {
	/* Commit message */
	Message string
	/* If set, commit only this linked repository (mount path relative to repo root) */
	Link string
	/* Array of link relative paths that have specific messages */
	LinkPaths []string
	/* Array of messages corresponding to each link path (parallel array with `link_paths`) */
	LinkMessages []string
	/* If set, commit only this layer (mount path relative to repo root) */
	Layer string
	/* Array of layer mount paths that have specific messages */
	LayerPaths []string
	/* Array of messages corresponding to each layer path (parallel array with `layer_paths`) */
	LayerMessages []string
}

type LoreRevisionCommitArgsFFI struct {
	/* Commit message */
	Message LoreString
	/* If set, commit only this linked repository (mount path relative to repo root) */
	Link LoreString
	/* Array of link relative paths that have specific messages */
	LinkPaths LoreStringArrayFFI
	/* Array of messages corresponding to each link path (parallel array with `link_paths`) */
	LinkMessages LoreStringArrayFFI
	/* If set, commit only this layer (mount path relative to repo root) */
	Layer LoreString
	/* Array of layer mount paths that have specific messages */
	LayerPaths LoreStringArrayFFI
	/* Array of messages corresponding to each layer path (parallel array with `layer_paths`) */
	LayerMessages LoreStringArrayFFI
}

func NewLoreRevisionCommitArgs(opts LoreRevisionCommitArgs) (LoreRevisionCommitArgsFFI, func()) {
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valLink, cleanupLink := NewLoreString(opts.Link)
	valLinkPaths, cleanupLinkPaths := NewLoreStringArray(opts.LinkPaths)
	valLinkMessages, cleanupLinkMessages := NewLoreStringArray(opts.LinkMessages)
	valLayer, cleanupLayer := NewLoreString(opts.Layer)
	valLayerPaths, cleanupLayerPaths := NewLoreStringArray(opts.LayerPaths)
	valLayerMessages, cleanupLayerMessages := NewLoreStringArray(opts.LayerMessages)

	cleanup := func() {
		cleanupMessage()
		cleanupLink()
		cleanupLinkPaths()
		cleanupLinkMessages()
		cleanupLayer()
		cleanupLayerPaths()
		cleanupLayerMessages()
	}

	return LoreRevisionCommitArgsFFI{
		Message:       valMessage,
		Link:          valLink,
		LinkPaths:     valLinkPaths,
		LinkMessages:  valLinkMessages,
		Layer:         valLayer,
		LayerPaths:    valLayerPaths,
		LayerMessages: valLayerMessages,
	}, cleanup
}

type LoreRevisionAmendArgs struct {
	/* New commit message */
	Message string
}

type LoreRevisionAmendArgsFFI struct {
	/* New commit message */
	Message LoreString
}

func NewLoreRevisionAmendArgs(opts LoreRevisionAmendArgs) (LoreRevisionAmendArgsFFI, func()) {
	valMessage, cleanupMessage := NewLoreString(opts.Message)

	cleanup := func() {
		cleanupMessage()
	}

	return LoreRevisionAmendArgsFFI{
		Message: valMessage,
	}, cleanup
}

type LoreRevisionInfoArgs struct {
	/* Revision to get info for; empty for current */
	Revision string
	/* Include delta against parent */
	Delta bool
	/* Include file metadata entries */
	Metadata bool
	/* Repository to read, through this instance; zero, or this instance's own ID, reads this
	instance's repository. Another repository's revision that names no branch, or an empty
	`revision`, is taken on that repository's default branch */
	Repository LorePartition
}

type LoreRevisionInfoArgsFFI struct {
	/* Revision to get info for; empty for current */
	Revision LoreString
	/* Include delta against parent */
	Delta uint8
	/* Include file metadata entries */
	Metadata uint8
	/* Repository to read, through this instance; zero, or this instance's own ID, reads this
	instance's repository. Another repository's revision that names no branch, or an empty
	`revision`, is taken on that repository's default branch */
	Repository LorePartition
}

func NewLoreRevisionInfoArgs(opts LoreRevisionInfoArgs) (LoreRevisionInfoArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valDelta, cleanupDelta := Newuint8(opts.Delta)
	valMetadata, cleanupMetadata := Newuint8(opts.Metadata)

	cleanup := func() {
		cleanupRevision()
		cleanupDelta()
		cleanupMetadata()
	}

	return LoreRevisionInfoArgsFFI{
		Revision:   valRevision,
		Delta:      valDelta,
		Metadata:   valMetadata,
		Repository: opts.Repository,
	}, cleanup
}

type LoreRevisionDiffArgs struct {
	/* Source revision to diff from */
	RevisionSource string
	/* Target revision to diff to; empty for current */
	RevisionTarget string
	/* Repository-relative paths to restrict the diff to; empty for all */
	Paths []string
	/* Send each listed file's patch, where it has one, after the file's event */
	FileDiff bool
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol bool
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline bool
}

type LoreRevisionDiffArgsFFI struct {
	/* Source revision to diff from */
	RevisionSource LoreString
	/* Target revision to diff to; empty for current */
	RevisionTarget LoreString
	/* Repository-relative paths to restrict the diff to; empty for all */
	Paths LoreStringArrayFFI
	/* Send each listed file's patch, where it has one, after the file's event */
	FileDiff uint8
	/* Number of unchanged context lines per unified-diff hunk */
	ContextLines uint32
	/* Treat lines that differ only in trailing whitespace as equal */
	IgnoreWhitespaceEol uint8
	/* Collapse runs of internal whitespace to a single space for comparison */
	IgnoreWhitespaceInline uint8
}

func NewLoreRevisionDiffArgs(opts LoreRevisionDiffArgs) (LoreRevisionDiffArgsFFI, func()) {
	valRevisionSource, cleanupRevisionSource := NewLoreString(opts.RevisionSource)
	valRevisionTarget, cleanupRevisionTarget := NewLoreString(opts.RevisionTarget)
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)
	valFileDiff, cleanupFileDiff := Newuint8(opts.FileDiff)
	valIgnoreWhitespaceEol, cleanupIgnoreWhitespaceEol := Newuint8(opts.IgnoreWhitespaceEol)
	valIgnoreWhitespaceInline, cleanupIgnoreWhitespaceInline := Newuint8(opts.IgnoreWhitespaceInline)

	cleanup := func() {
		cleanupRevisionSource()
		cleanupRevisionTarget()
		cleanupPaths()
		cleanupFileDiff()
		cleanupIgnoreWhitespaceEol()
		cleanupIgnoreWhitespaceInline()
	}

	return LoreRevisionDiffArgsFFI{
		RevisionSource:         valRevisionSource,
		RevisionTarget:         valRevisionTarget,
		Paths:                  valPaths,
		FileDiff:               valFileDiff,
		ContextLines:           opts.ContextLines,
		IgnoreWhitespaceEol:    valIgnoreWhitespaceEol,
		IgnoreWhitespaceInline: valIgnoreWhitespaceInline,
	}, cleanup
}

type LoreRevisionFindArgs struct {
	/* Metadata key to search for; non-empty selects key/value search */
	Key string
	/* Metadata value to match against `key` */
	Value string
	/* Revision number to search for when `key` is empty; 0 disables */
	Number uint64
}

type LoreRevisionFindArgsFFI struct {
	/* Metadata key to search for; non-empty selects key/value search */
	Key LoreString
	/* Metadata value to match against `key` */
	Value LoreString
	/* Revision number to search for when `key` is empty; 0 disables */
	Number uint64
}

func NewLoreRevisionFindArgs(opts LoreRevisionFindArgs) (LoreRevisionFindArgsFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)
	valValue, cleanupValue := NewLoreString(opts.Value)

	cleanup := func() {
		cleanupKey()
		cleanupValue()
	}

	return LoreRevisionFindArgsFFI{
		Key:    valKey,
		Value:  valValue,
		Number: opts.Number,
	}, cleanup
}

type LoreRevisionHistoryArgs struct {
	/* Start from this revision; empty for current */
	Revision string
	/* Restrict to this branch; empty for current */
	Branch string
	/* Stop at revisions created before this date (milliseconds since the
	Unix epoch; 0 disables) */
	Date uint64
	/* Maximum number of revisions to return; 0 for unlimited */
	Length uint32
	/* Stop when reaching a different branch */
	OnlyBranch bool
}

type LoreRevisionHistoryArgsFFI struct {
	/* Start from this revision; empty for current */
	Revision LoreString
	/* Restrict to this branch; empty for current */
	Branch LoreString
	/* Stop at revisions created before this date (milliseconds since the
	Unix epoch; 0 disables) */
	Date uint64
	/* Maximum number of revisions to return; 0 for unlimited */
	Length uint32
	/* Stop when reaching a different branch */
	OnlyBranch uint8
}

func NewLoreRevisionHistoryArgs(opts LoreRevisionHistoryArgs) (LoreRevisionHistoryArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valBranch, cleanupBranch := NewLoreString(opts.Branch)
	valOnlyBranch, cleanupOnlyBranch := Newuint8(opts.OnlyBranch)

	cleanup := func() {
		cleanupRevision()
		cleanupBranch()
		cleanupOnlyBranch()
	}

	return LoreRevisionHistoryArgsFFI{
		Revision:   valRevision,
		Branch:     valBranch,
		Date:       opts.Date,
		Length:     opts.Length,
		OnlyBranch: valOnlyBranch,
	}, cleanup
}

type LoreRevisionRestoreArgs struct {
	/* Commit message for the restored revision */
	Message string
}

type LoreRevisionRestoreArgsFFI struct {
	/* Commit message for the restored revision */
	Message LoreString
}

func NewLoreRevisionRestoreArgs(opts LoreRevisionRestoreArgs) (LoreRevisionRestoreArgsFFI, func()) {
	valMessage, cleanupMessage := NewLoreString(opts.Message)

	cleanup := func() {
		cleanupMessage()
	}

	return LoreRevisionRestoreArgsFFI{
		Message: valMessage,
	}, cleanup
}

type LoreRevisionMetadataClearArgs struct {
	Unused int
}

type LoreRevisionMetadataClearArgsFFI struct {
	Unused int
}

func NewLoreRevisionMetadataClearArgs(opts LoreRevisionMetadataClearArgs) (LoreRevisionMetadataClearArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionMetadataClearArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRevisionMetadataGetArgs struct {
	/* Metadata key to look up */
	Key string
	/* Revision to get metadata for; empty for current */
	Revision string
}

type LoreRevisionMetadataGetArgsFFI struct {
	/* Metadata key to look up */
	Key LoreString
	/* Revision to get metadata for; empty for current */
	Revision LoreString
}

func NewLoreRevisionMetadataGetArgs(opts LoreRevisionMetadataGetArgs) (LoreRevisionMetadataGetArgsFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)
	valRevision, cleanupRevision := NewLoreString(opts.Revision)

	cleanup := func() {
		cleanupKey()
		cleanupRevision()
	}

	return LoreRevisionMetadataGetArgsFFI{
		Key:      valKey,
		Revision: valRevision,
	}, cleanup
}

type LoreRevisionMetadataListArgs struct {
	/* Revision to list metadata for; empty for current */
	Revision string
}

type LoreRevisionMetadataListArgsFFI struct {
	/* Revision to list metadata for; empty for current */
	Revision LoreString
}

func NewLoreRevisionMetadataListArgs(opts LoreRevisionMetadataListArgs) (LoreRevisionMetadataListArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)

	cleanup := func() {
		cleanupRevision()
	}

	return LoreRevisionMetadataListArgsFFI{
		Revision: valRevision,
	}, cleanup
}

type LoreRevisionMetadataSetArgs struct {
	/* Metadata keys (parallel with `values` and `formats`) */
	Keys []string
	/* Metadata values, decoded per the matching format. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values []string
	/* Value type for each entry */
	Formats LoreMetadataTypeArray
}

type LoreRevisionMetadataSetArgsFFI struct {
	/* Metadata keys (parallel with `values` and `formats`) */
	Keys LoreStringArrayFFI
	/* Metadata values, decoded per the matching format. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values LoreStringArrayFFI
	/* Value type for each entry */
	Formats LoreMetadataTypeArrayFFI
}

func NewLoreRevisionMetadataSetArgs(opts LoreRevisionMetadataSetArgs) (LoreRevisionMetadataSetArgsFFI, func()) {
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)
	valValues, cleanupValues := NewLoreStringArray(opts.Values)
	valFormats, cleanupFormats := NewLoreMetadataTypeArray(opts.Formats)

	cleanup := func() {
		cleanupKeys()
		cleanupValues()
		cleanupFormats()
	}

	return LoreRevisionMetadataSetArgsFFI{
		Keys:    valKeys,
		Values:  valValues,
		Formats: valFormats,
	}, cleanup
}

type LoreRevisionSyncArgs struct {
	/* Revision to synchronize to; empty for branch tip */
	Revision string
	/* Fast forward and keep local changes when syncing to a local revision */
	ForwardChanges bool
	/* Reset local modified files to match the incoming revision */
	Reset bool
	/* Root files for dependency-based selective sync. A root file inside a link is skipped, and
	error code 9 (not supported) is returned when every root file is. */
	RootFiles []string
	/* Tags to filter dependencies by during resolution */
	DependencyTags []string
	/* Follow transitive dependencies recursively */
	DependencyRecursive bool
	/* Maximum dependency traversal depth; 0 means unlimited */
	DependencyDepthLimit uint32
	/* View filter file to leave the working files materialized under; empty to keep the view the
	instance holds */
	View string
}

type LoreRevisionSyncArgsFFI struct {
	/* Revision to synchronize to; empty for branch tip */
	Revision LoreString
	/* Fast forward and keep local changes when syncing to a local revision */
	ForwardChanges uint8
	/* Reset local modified files to match the incoming revision */
	Reset uint8
	/* Root files for dependency-based selective sync. A root file inside a link is skipped, and
	error code 9 (not supported) is returned when every root file is. */
	RootFiles LoreStringArrayFFI
	/* Tags to filter dependencies by during resolution */
	DependencyTags LoreStringArrayFFI
	/* Follow transitive dependencies recursively */
	DependencyRecursive uint8
	/* Maximum dependency traversal depth; 0 means unlimited */
	DependencyDepthLimit uint32
	/* View filter file to leave the working files materialized under; empty to keep the view the
	instance holds */
	View LoreString
}

func NewLoreRevisionSyncArgs(opts LoreRevisionSyncArgs) (LoreRevisionSyncArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valForwardChanges, cleanupForwardChanges := Newuint8(opts.ForwardChanges)
	valReset, cleanupReset := Newuint8(opts.Reset)
	valRootFiles, cleanupRootFiles := NewLoreStringArray(opts.RootFiles)
	valDependencyTags, cleanupDependencyTags := NewLoreStringArray(opts.DependencyTags)
	valDependencyRecursive, cleanupDependencyRecursive := Newuint8(opts.DependencyRecursive)
	valView, cleanupView := NewLoreString(opts.View)

	cleanup := func() {
		cleanupRevision()
		cleanupForwardChanges()
		cleanupReset()
		cleanupRootFiles()
		cleanupDependencyTags()
		cleanupDependencyRecursive()
		cleanupView()
	}

	return LoreRevisionSyncArgsFFI{
		Revision:             valRevision,
		ForwardChanges:       valForwardChanges,
		Reset:                valReset,
		RootFiles:            valRootFiles,
		DependencyTags:       valDependencyTags,
		DependencyRecursive:  valDependencyRecursive,
		DependencyDepthLimit: opts.DependencyDepthLimit,
		View:                 valView,
	}, cleanup
}

type LoreRevisionBisectArgs struct {
	/* Starting (known-good) revision of the bisect range */
	Start string
	/* Ending (known-bad) revision of the bisect range */
	End string
}

type LoreRevisionBisectArgsFFI struct {
	/* Starting (known-good) revision of the bisect range */
	Start LoreString
	/* Ending (known-bad) revision of the bisect range */
	End LoreString
}

func NewLoreRevisionBisectArgs(opts LoreRevisionBisectArgs) (LoreRevisionBisectArgsFFI, func()) {
	valStart, cleanupStart := NewLoreString(opts.Start)
	valEnd, cleanupEnd := NewLoreString(opts.End)

	cleanup := func() {
		cleanupStart()
		cleanupEnd()
	}

	return LoreRevisionBisectArgsFFI{
		Start: valStart,
		End:   valEnd,
	}, cleanup
}

type LoreRevisionCherryPickArgs struct {
	/* Revision to cherry pick */
	Revision string
	/* Message to use for an auto-commit if no conflicts arise; empty uses the
	picked revision's message */
	Message string
	/* Disable auto-commit even if no conflicts arise */
	NoCommit bool
	/* Metadata keys to carry from the picked revision onto the revision this
	creates. Empty carries nothing; the single entry `*` carries every key
	that is not reserved to the cherry-pick itself. */
	InheritMetadata []string
}

type LoreRevisionCherryPickArgsFFI struct {
	/* Revision to cherry pick */
	Revision LoreString
	/* Message to use for an auto-commit if no conflicts arise; empty uses the
	picked revision's message */
	Message LoreString
	/* Disable auto-commit even if no conflicts arise */
	NoCommit uint8
	/* Metadata keys to carry from the picked revision onto the revision this
	creates. Empty carries nothing; the single entry `*` carries every key
	that is not reserved to the cherry-pick itself. */
	InheritMetadata LoreStringArrayFFI
}

func NewLoreRevisionCherryPickArgs(opts LoreRevisionCherryPickArgs) (LoreRevisionCherryPickArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valNoCommit, cleanupNoCommit := Newuint8(opts.NoCommit)
	valInheritMetadata, cleanupInheritMetadata := NewLoreStringArray(opts.InheritMetadata)

	cleanup := func() {
		cleanupRevision()
		cleanupMessage()
		cleanupNoCommit()
		cleanupInheritMetadata()
	}

	return LoreRevisionCherryPickArgsFFI{
		Revision:        valRevision,
		Message:         valMessage,
		NoCommit:        valNoCommit,
		InheritMetadata: valInheritMetadata,
	}, cleanup
}

type LoreRevisionRevertArgs struct {
	/* Revision to revert */
	Revision string
	/* Message to use for an auto-commit if no conflicts arise */
	Message string
	/* Disable auto-commit even if no conflicts arise */
	NoCommit bool
}

type LoreRevisionRevertArgsFFI struct {
	/* Revision to revert */
	Revision LoreString
	/* Message to use for an auto-commit if no conflicts arise */
	Message LoreString
	/* Disable auto-commit even if no conflicts arise */
	NoCommit uint8
}

func NewLoreRevisionRevertArgs(opts LoreRevisionRevertArgs) (LoreRevisionRevertArgsFFI, func()) {
	valRevision, cleanupRevision := NewLoreString(opts.Revision)
	valMessage, cleanupMessage := NewLoreString(opts.Message)
	valNoCommit, cleanupNoCommit := Newuint8(opts.NoCommit)

	cleanup := func() {
		cleanupRevision()
		cleanupMessage()
		cleanupNoCommit()
	}

	return LoreRevisionRevertArgsFFI{
		Revision: valRevision,
		Message:  valMessage,
		NoCommit: valNoCommit,
	}, cleanup
}

type LoreRevisionRevertAbortArgs struct {
	Unused int
}

type LoreRevisionRevertAbortArgsFFI struct {
	Unused int
}

func NewLoreRevisionRevertAbortArgs(opts LoreRevisionRevertAbortArgs) (LoreRevisionRevertAbortArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionRevertAbortArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRevisionRevertUnresolveArgs struct {
	/* Repository-relative paths to mark unresolved */
	Paths []string
}

type LoreRevisionRevertUnresolveArgsFFI struct {
	/* Repository-relative paths to mark unresolved */
	Paths LoreStringArrayFFI
}

func NewLoreRevisionRevertUnresolveArgs(opts LoreRevisionRevertUnresolveArgs) (LoreRevisionRevertUnresolveArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreRevisionRevertUnresolveArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreRevisionRevertRestartArgs struct {
	/* Repository-relative paths to re-materialize for resolution */
	Paths []string
}

type LoreRevisionRevertRestartArgsFFI struct {
	/* Repository-relative paths to re-materialize for resolution */
	Paths LoreStringArrayFFI
}

func NewLoreRevisionRevertRestartArgs(opts LoreRevisionRevertRestartArgs) (LoreRevisionRevertRestartArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreRevisionRevertRestartArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreRevisionRevertResolveArgs struct {
	/* Repository-relative paths to mark resolved */
	Paths []string
}

type LoreRevisionRevertResolveArgsFFI struct {
	/* Repository-relative paths to mark resolved */
	Paths LoreStringArrayFFI
}

func NewLoreRevisionRevertResolveArgs(opts LoreRevisionRevertResolveArgs) (LoreRevisionRevertResolveArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreRevisionRevertResolveArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreRevisionRevertResolveMineArgs struct {
	/* Repository-relative paths to resolve in favor of "mine" */
	Paths []string
}

type LoreRevisionRevertResolveMineArgsFFI struct {
	/* Repository-relative paths to resolve in favor of "mine" */
	Paths LoreStringArrayFFI
}

func NewLoreRevisionRevertResolveMineArgs(opts LoreRevisionRevertResolveMineArgs) (LoreRevisionRevertResolveMineArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreRevisionRevertResolveMineArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreRevisionRevertResolveTheirsArgs struct {
	/* Repository-relative paths to resolve in favor of "theirs" */
	Paths []string
}

type LoreRevisionRevertResolveTheirsArgsFFI struct {
	/* Repository-relative paths to resolve in favor of "theirs" */
	Paths LoreStringArrayFFI
}

func NewLoreRevisionRevertResolveTheirsArgs(opts LoreRevisionRevertResolveTheirsArgs) (LoreRevisionRevertResolveTheirsArgsFFI, func()) {
	valPaths, cleanupPaths := NewLoreStringArray(opts.Paths)

	cleanup := func() {
		cleanupPaths()
	}

	return LoreRevisionRevertResolveTheirsArgsFFI{
		Paths: valPaths,
	}, cleanup
}

type LoreSharedStoreCreateArgs struct {
	/* Remote URL backing the store */
	RemoteUrl string
	/* Path where the store will be created; empty string uses the default location */
	Path string
	/* Set this as the default shared store in the global config */
	MakeDefault bool
	/* Bytes the store holds before compaction reclaims space; 0 uses the default of 10 GiB */
	MaxSize uint64
	/* Fragments the store holds before eviction removes some; 0 uses the default of 2000000. The
	periodic eviction pass treats a value below 1048576 as 1048576 */
	MaxCapacity uint64
}

type LoreSharedStoreCreateArgsFFI struct {
	/* Remote URL backing the store */
	RemoteUrl LoreString
	/* Path where the store will be created; empty string uses the default location */
	Path LoreString
	/* Set this as the default shared store in the global config */
	MakeDefault uint8
	/* Bytes the store holds before compaction reclaims space; 0 uses the default of 10 GiB */
	MaxSize uint64
	/* Fragments the store holds before eviction removes some; 0 uses the default of 2000000. The
	periodic eviction pass treats a value below 1048576 as 1048576 */
	MaxCapacity uint64
}

func NewLoreSharedStoreCreateArgs(opts LoreSharedStoreCreateArgs) (LoreSharedStoreCreateArgsFFI, func()) {
	valRemoteUrl, cleanupRemoteUrl := NewLoreString(opts.RemoteUrl)
	valPath, cleanupPath := NewLoreString(opts.Path)
	valMakeDefault, cleanupMakeDefault := Newuint8(opts.MakeDefault)

	cleanup := func() {
		cleanupRemoteUrl()
		cleanupPath()
		cleanupMakeDefault()
	}

	return LoreSharedStoreCreateArgsFFI{
		RemoteUrl:   valRemoteUrl,
		Path:        valPath,
		MakeDefault: valMakeDefault,
		MaxSize:     opts.MaxSize,
		MaxCapacity: opts.MaxCapacity,
	}, cleanup
}

type LoreSharedStoreInfoArgs struct {
	Unused int
}

type LoreSharedStoreInfoArgsFFI struct {
	Unused int
}

func NewLoreSharedStoreInfoArgs(opts LoreSharedStoreInfoArgs) (LoreSharedStoreInfoArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreSharedStoreInfoArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreSharedStoreListArgs struct {
	/* Whether to load each shared store to search for each instance using it. A store another
	process still holds after the listing's wait is listed without its instances. */
	IncludeInstances bool
}

type LoreSharedStoreListArgsFFI struct {
	/* Whether to load each shared store to search for each instance using it. A store another
	process still holds after the listing's wait is listed without its instances. */
	IncludeInstances uint8
}

func NewLoreSharedStoreListArgs(opts LoreSharedStoreListArgs) (LoreSharedStoreListArgsFFI, func()) {
	valIncludeInstances, cleanupIncludeInstances := Newuint8(opts.IncludeInstances)

	cleanup := func() {
		cleanupIncludeInstances()
	}

	return LoreSharedStoreListArgsFFI{
		IncludeInstances: valIncludeInstances,
	}, cleanup
}

type LoreSharedStoreSetUseAutomaticallyArgs struct {
	/* Automatically use the shared store */
	Enabled bool
}

type LoreSharedStoreSetUseAutomaticallyArgsFFI struct {
	/* Automatically use the shared store */
	Enabled uint8
}

func NewLoreSharedStoreSetUseAutomaticallyArgs(opts LoreSharedStoreSetUseAutomaticallyArgs) (LoreSharedStoreSetUseAutomaticallyArgsFFI, func()) {
	valEnabled, cleanupEnabled := Newuint8(opts.Enabled)

	cleanup := func() {
		cleanupEnabled()
	}

	return LoreSharedStoreSetUseAutomaticallyArgsFFI{
		Enabled: valEnabled,
	}, cleanup
}

type LoreStorageOpenArgs struct {
	/* Path to an existing lore repository; must be empty when `in_memory` is set */
	RepositoryPath string
	/* Open a fresh in-memory store; `repository_path` must then be empty */
	InMemory bool
	/* Remote endpoint binding for ops that consult a peer; honored only when `has_remote_config` is set */
	RemoteConfig LoreStorageRemoteConfig
	/* Activate `remote_config`; otherwise the handle has no remote */
	HasRemoteConfig bool
	/* Alias of `globals.trust_remote` for this handle: the handle trusts its remote when either is
	set, so payloads fetched from it have only their sizes checked against their length and are
	never hashed. Payloads the local store holds are never hashed either way. */
	SkipVerify bool
	/* Soft cap on total immutable-store bytes (compactor target). A non-zero cache target enables
	incremental background GC for the handle; `0` then selects the default. A store this
	process already has open takes these targets; a shared store keeps its own instead */
	CacheTargetBytes uint64
	/* Soft cap on immutable-store fragment count (evictor target). A non-zero cache target enables
	incremental background GC for the handle; `0` then selects the default. A store this
	process already has open takes these targets; a shared store keeps its own instead */
	CacheTargetFragments uint64
}

type LoreStorageOpenArgsFFI struct {
	/* Path to an existing lore repository; must be empty when `in_memory` is set */
	RepositoryPath LoreString
	/* Open a fresh in-memory store; `repository_path` must then be empty */
	InMemory uint8
	/* Remote endpoint binding for ops that consult a peer; honored only when `has_remote_config` is set */
	RemoteConfig LoreStorageRemoteConfig
	/* Activate `remote_config`; otherwise the handle has no remote */
	HasRemoteConfig uint8
	/* Alias of `globals.trust_remote` for this handle: the handle trusts its remote when either is
	set, so payloads fetched from it have only their sizes checked against their length and are
	never hashed. Payloads the local store holds are never hashed either way. */
	SkipVerify uint8
	/* Soft cap on total immutable-store bytes (compactor target). A non-zero cache target enables
	incremental background GC for the handle; `0` then selects the default. A store this
	process already has open takes these targets; a shared store keeps its own instead */
	CacheTargetBytes uint64
	/* Soft cap on immutable-store fragment count (evictor target). A non-zero cache target enables
	incremental background GC for the handle; `0` then selects the default. A store this
	process already has open takes these targets; a shared store keeps its own instead */
	CacheTargetFragments uint64
}

func NewLoreStorageOpenArgs(opts LoreStorageOpenArgs) (LoreStorageOpenArgsFFI, func()) {
	valRepositoryPath, cleanupRepositoryPath := NewLoreString(opts.RepositoryPath)
	valInMemory, cleanupInMemory := Newuint8(opts.InMemory)
	valHasRemoteConfig, cleanupHasRemoteConfig := Newuint8(opts.HasRemoteConfig)
	valSkipVerify, cleanupSkipVerify := Newuint8(opts.SkipVerify)

	cleanup := func() {
		cleanupRepositoryPath()
		cleanupInMemory()
		cleanupHasRemoteConfig()
		cleanupSkipVerify()
	}

	return LoreStorageOpenArgsFFI{
		RepositoryPath:       valRepositoryPath,
		InMemory:             valInMemory,
		RemoteConfig:         opts.RemoteConfig,
		HasRemoteConfig:      valHasRemoteConfig,
		SkipVerify:           valSkipVerify,
		CacheTargetBytes:     opts.CacheTargetBytes,
		CacheTargetFragments: opts.CacheTargetFragments,
	}, cleanup
}

type LoreStoragePutArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Buffers to store; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutItemArray
}

type LoreStoragePutArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Buffers to store; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutItemArrayFFI
}

func NewLoreStoragePutArgs(opts LoreStoragePutArgs) (LoreStoragePutArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStoragePutItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStoragePutArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageGetArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to read; each runs independently and emits its own event sequence */
	Items LoreStorageGetItemArray
}

type LoreStorageGetArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to read; each runs independently and emits its own event sequence */
	Items LoreStorageGetItemArrayFFI
}

func NewLoreStorageGetArgs(opts LoreStorageGetArgs) (LoreStorageGetArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageGetItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageGetArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageGetResolvedArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to resolve and read; each runs independently and emits its own event sequence */
	Items LoreStorageGetResolvedItemArray
}

type LoreStorageGetResolvedArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to resolve and read; each runs independently and emits its own event sequence */
	Items LoreStorageGetResolvedItemArrayFFI
}

func NewLoreStorageGetResolvedArgs(opts LoreStorageGetResolvedArgs) (LoreStorageGetResolvedArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageGetResolvedItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageGetResolvedArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStoragePutResolvedArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Buffers to store and publish; each runs independently and emits its own
	`PUT_ITEM_COMPLETE` */
	Items LoreStoragePutResolvedItemArray
}

type LoreStoragePutResolvedArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Buffers to store and publish; each runs independently and emits its own
	`PUT_ITEM_COMPLETE` */
	Items LoreStoragePutResolvedItemArrayFFI
}

func NewLoreStoragePutResolvedArgs(opts LoreStoragePutResolvedArgs) (LoreStoragePutResolvedArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStoragePutResolvedItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStoragePutResolvedArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageCloseArgs struct {
	/* Handle to release; from `LORE_EVENT_STORAGE_OPENED` */
	Handle LoreStore
	/* Non-zero to release the handle without flushing its stores. What the handle, and the
	revision trees closed while it was open, wrote that no flush has written is lost once
	nothing holds the stores. */
	SkipFlush bool
}

type LoreStorageCloseArgsFFI struct {
	/* Handle to release; from `LORE_EVENT_STORAGE_OPENED` */
	Handle LoreStore
	/* Non-zero to release the handle without flushing its stores. What the handle, and the
	revision trees closed while it was open, wrote that no flush has written is lost once
	nothing holds the stores. */
	SkipFlush uint8
}

func NewLoreStorageCloseArgs(opts LoreStorageCloseArgs) (LoreStorageCloseArgsFFI, func()) {
	valSkipFlush, cleanupSkipFlush := Newuint8(opts.SkipFlush)

	cleanup := func() {
		cleanupSkipFlush()
	}

	return LoreStorageCloseArgsFFI{
		Handle:    opts.Handle,
		SkipFlush: valSkipFlush,
	}, cleanup
}

type LoreStorageFlushArgs struct {
	/* Open handle whose pending writes to flush */
	Handle LoreStore
}

type LoreStorageFlushArgsFFI struct {
	/* Open handle whose pending writes to flush */
	Handle LoreStore
}

func NewLoreStorageFlushArgs(opts LoreStorageFlushArgs) (LoreStorageFlushArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreStorageFlushArgsFFI{
		Handle: opts.Handle,
	}, cleanup
}

type LoreStorageGetMetadataArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to look up; each runs independently and emits its own `GET_METADATA_ITEM_COMPLETE` */
	Items LoreStorageGetMetadataItemArray
}

type LoreStorageGetMetadataArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to look up; each runs independently and emits its own `GET_METADATA_ITEM_COMPLETE` */
	Items LoreStorageGetMetadataItemArrayFFI
}

func NewLoreStorageGetMetadataArgs(opts LoreStorageGetMetadataArgs) (LoreStorageGetMetadataArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageGetMetadataItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageGetMetadataArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageObliterateArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to delete; each runs independently and emits its own `OBLITERATE_ITEM_COMPLETE` */
	Items LoreStorageObliterateItemArray
}

type LoreStorageObliterateArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses to delete; each runs independently and emits its own `OBLITERATE_ITEM_COMPLETE` */
	Items LoreStorageObliterateItemArrayFFI
}

func NewLoreStorageObliterateArgs(opts LoreStorageObliterateArgs) (LoreStorageObliterateArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageObliterateItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageObliterateArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageMutableLoadArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to read; each runs independently and emits its own `MUTABLE_LOAD_ITEM_COMPLETE` */
	Items LoreStorageMutableLoadItemArray
}

type LoreStorageMutableLoadArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to read; each runs independently and emits its own `MUTABLE_LOAD_ITEM_COMPLETE` */
	Items LoreStorageMutableLoadItemArrayFFI
}

func NewLoreStorageMutableLoadArgs(opts LoreStorageMutableLoadArgs) (LoreStorageMutableLoadArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageMutableLoadItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageMutableLoadArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageMutableStoreArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Key-value pairs to write; each runs independently and emits its own `MUTABLE_STORE_ITEM_COMPLETE` */
	Items LoreStorageMutableStoreItemArray
}

type LoreStorageMutableStoreArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Key-value pairs to write; each runs independently and emits its own `MUTABLE_STORE_ITEM_COMPLETE` */
	Items LoreStorageMutableStoreItemArrayFFI
}

func NewLoreStorageMutableStoreArgs(opts LoreStorageMutableStoreArgs) (LoreStorageMutableStoreArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageMutableStoreItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageMutableStoreArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageMutableCompareAndSwapArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Swaps to perform; each runs independently and emits its own `MUTABLE_COMPARE_AND_SWAP_ITEM_COMPLETE` */
	Items LoreStorageMutableCompareAndSwapItemArray
}

type LoreStorageMutableCompareAndSwapArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Swaps to perform; each runs independently and emits its own `MUTABLE_COMPARE_AND_SWAP_ITEM_COMPLETE` */
	Items LoreStorageMutableCompareAndSwapItemArrayFFI
}

func NewLoreStorageMutableCompareAndSwapArgs(opts LoreStorageMutableCompareAndSwapArgs) (LoreStorageMutableCompareAndSwapArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageMutableCompareAndSwapItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageMutableCompareAndSwapArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageMutableListArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Listings to perform; each runs independently and emits its own entries and terminal event */
	Items LoreStorageMutableListItemArray
}

type LoreStorageMutableListArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Listings to perform; each runs independently and emits its own entries and terminal event */
	Items LoreStorageMutableListItemArrayFFI
}

func NewLoreStorageMutableListArgs(opts LoreStorageMutableListArgs) (LoreStorageMutableListArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageMutableListItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageMutableListArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageCopyArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Copy requests; each runs independently and emits its own `COPY_ITEM_COMPLETE` */
	Items LoreStorageCopyItemArray
}

type LoreStorageCopyArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Copy requests; each runs independently and emits its own `COPY_ITEM_COMPLETE` */
	Items LoreStorageCopyItemArrayFFI
}

func NewLoreStorageCopyArgs(opts LoreStorageCopyArgs) (LoreStorageCopyArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageCopyItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageCopyArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStoragePutFileArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Files to store; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutFileItemArray
}

type LoreStoragePutFileArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Files to store; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutFileItemArrayFFI
}

func NewLoreStoragePutFileArgs(opts LoreStoragePutFileArgs) (LoreStoragePutFileArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStoragePutFileItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStoragePutFileArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageGetFileArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses and destination paths; each runs independently */
	Items LoreStorageGetFileItemArray
}

type LoreStorageGetFileArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Addresses and destination paths; each runs independently */
	Items LoreStorageGetFileItemArrayFFI
}

func NewLoreStorageGetFileArgs(opts LoreStorageGetFileArgs) (LoreStorageGetFileArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageGetFileItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageGetFileArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStoragePutFileResolvedArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Files to store and publish; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutFileResolvedItemArray
}

type LoreStoragePutFileResolvedArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Files to store and publish; each runs independently and emits its own `PUT_ITEM_COMPLETE` */
	Items LoreStoragePutFileResolvedItemArrayFFI
}

func NewLoreStoragePutFileResolvedArgs(opts LoreStoragePutFileResolvedArgs) (LoreStoragePutFileResolvedArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStoragePutFileResolvedItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStoragePutFileResolvedArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageGetFileResolvedArgs struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to resolve and destination paths; each runs independently and emits its own
	`GET_ITEM_COMPLETE` */
	Items LoreStorageGetFileResolvedItemArray
}

type LoreStorageGetFileResolvedArgsFFI struct {
	/* Open storage handle */
	Handle LoreStore
	/* Keys to resolve and destination paths; each runs independently and emits its own
	`GET_ITEM_COMPLETE` */
	Items LoreStorageGetFileResolvedItemArrayFFI
}

func NewLoreStorageGetFileResolvedArgs(opts LoreStorageGetFileResolvedArgs) (LoreStorageGetFileResolvedArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageGetFileResolvedItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageGetFileResolvedArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreStorageUploadArgs struct {
	/* Open storage handle; must have been opened with `remote_config` */
	Handle LoreStore
	/* Addresses to push to remote; each runs independently and emits its own `UPLOAD_ITEM_COMPLETE` */
	Items LoreStorageUploadItemArray
}

type LoreStorageUploadArgsFFI struct {
	/* Open storage handle; must have been opened with `remote_config` */
	Handle LoreStore
	/* Addresses to push to remote; each runs independently and emits its own `UPLOAD_ITEM_COMPLETE` */
	Items LoreStorageUploadItemArrayFFI
}

func NewLoreStorageUploadArgs(opts LoreStorageUploadArgs) (LoreStorageUploadArgsFFI, func()) {
	valItems, cleanupItems := NewLoreStorageUploadItemArray(opts.Items)

	cleanup := func() {
		cleanupItems()
	}

	return LoreStorageUploadArgsFFI{
		Handle: opts.Handle,
		Items:  valItems,
	}, cleanup
}

type LoreServiceStartArgs struct {
	Unused int
}

type LoreServiceStartArgsFFI struct {
	Unused int
}

func NewLoreServiceStartArgs(opts LoreServiceStartArgs) (LoreServiceStartArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreServiceStartArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreServiceStopArgs struct {
	Unused int
}

type LoreServiceStopArgsFFI struct {
	Unused int
}

func NewLoreServiceStopArgs(opts LoreServiceStopArgs) (LoreServiceStopArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreServiceStopArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreServiceStatusArgs struct {
	Unused int
}

type LoreServiceStatusArgsFFI struct {
	Unused int
}

func NewLoreServiceStatusArgs(opts LoreServiceStatusArgs) (LoreServiceStatusArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreServiceStatusArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreServiceSetExecutableArgs struct {
	/* Path of the executable to start as the service. Empty clears the setting,
	which prevents auto-starting the service but can still can connect to an
	already running service. */
	Executable string
}

type LoreServiceSetExecutableArgsFFI struct {
	/* Path of the executable to start as the service. Empty clears the setting,
	which prevents auto-starting the service but can still can connect to an
	already running service. */
	Executable LoreString
}

func NewLoreServiceSetExecutableArgs(opts LoreServiceSetExecutableArgs) (LoreServiceSetExecutableArgsFFI, func()) {
	valExecutable, cleanupExecutable := NewLoreString(opts.Executable)

	cleanup := func() {
		cleanupExecutable()
	}

	return LoreServiceSetExecutableArgsFFI{
		Executable: valExecutable,
	}, cleanup
}

type LoreServiceSetExternalDirectoryArgs struct {
	/* The new external root: an absolute path, one relative to the caller's working directory,
	or empty for the default location in the global data directory. */
	Path string
	/* Point the setting at `path`, a root that holds the marker of this global data directory's
	root ID and generation, or any marker where `external-root` is missing, and move nothing. */
	Adopt bool
	/* Give up the unavailable current root for a new, empty one at `path`, and move nothing. */
	Abandon bool
}

type LoreServiceSetExternalDirectoryArgsFFI struct {
	/* The new external root: an absolute path, one relative to the caller's working directory,
	or empty for the default location in the global data directory. */
	Path LoreString
	/* Point the setting at `path`, a root that holds the marker of this global data directory's
	root ID and generation, or any marker where `external-root` is missing, and move nothing. */
	Adopt uint8
	/* Give up the unavailable current root for a new, empty one at `path`, and move nothing. */
	Abandon uint8
}

func NewLoreServiceSetExternalDirectoryArgs(opts LoreServiceSetExternalDirectoryArgs) (LoreServiceSetExternalDirectoryArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)
	valAdopt, cleanupAdopt := Newuint8(opts.Adopt)
	valAbandon, cleanupAbandon := Newuint8(opts.Abandon)

	cleanup := func() {
		cleanupPath()
		cleanupAdopt()
		cleanupAbandon()
	}

	return LoreServiceSetExternalDirectoryArgsFFI{
		Path:    valPath,
		Adopt:   valAdopt,
		Abandon: valAbandon,
	}, cleanup
}

type LoreServiceSetUseAutomaticallyArgs struct {
	/* Carry out commands in the service rather than in the process that was run */
	Enabled bool
}

type LoreServiceSetUseAutomaticallyArgsFFI struct {
	/* Carry out commands in the service rather than in the process that was run */
	Enabled uint8
}

func NewLoreServiceSetUseAutomaticallyArgs(opts LoreServiceSetUseAutomaticallyArgs) (LoreServiceSetUseAutomaticallyArgsFFI, func()) {
	valEnabled, cleanupEnabled := Newuint8(opts.Enabled)

	cleanup := func() {
		cleanupEnabled()
	}

	return LoreServiceSetUseAutomaticallyArgsFFI{
		Enabled: valEnabled,
	}, cleanup
}

type LoreNotificationSubscribeArgs struct {
	Unused int
}

type LoreNotificationSubscribeArgsFFI struct {
	Unused int
}

func NewLoreNotificationSubscribeArgs(opts LoreNotificationSubscribeArgs) (LoreNotificationSubscribeArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreNotificationSubscribeArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreNotificationUnsubscribeArgs struct {
	Unused int
}

type LoreNotificationUnsubscribeArgsFFI struct {
	Unused int
}

func NewLoreNotificationUnsubscribeArgs(opts LoreNotificationUnsubscribeArgs) (LoreNotificationUnsubscribeArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreNotificationUnsubscribeArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryMetadataGetArgs struct {
	/* Metadata key to fetch; empty string lists all entries */
	Key string
}

type LoreRepositoryMetadataGetArgsFFI struct {
	/* Metadata key to fetch; empty string lists all entries */
	Key LoreString
}

func NewLoreRepositoryMetadataGetArgs(opts LoreRepositoryMetadataGetArgs) (LoreRepositoryMetadataGetArgsFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupKey()
	}

	return LoreRepositoryMetadataGetArgsFFI{
		Key: valKey,
	}, cleanup
}

type LoreRepositoryMetadataSetArgs struct {
	/* Metadata keys to set, positionally aligned with `values` and `formats` */
	Keys []string
	/* Values to set, one per key, encoded per the matching `formats` entry. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values []string
	/* Value format/type for each key-value pair */
	Formats LoreMetadataTypeArray
}

type LoreRepositoryMetadataSetArgsFFI struct {
	/* Metadata keys to set, positionally aligned with `values` and `formats` */
	Keys LoreStringArrayFFI
	/* Values to set, one per key, encoded per the matching `formats` entry. A value with the format
	`LORE_METADATA_TYPE_BINARY` is the UTF-8 path of a file: Lore stores the file's content and
	records its address as a `LORE_METADATA_TYPE_ADDRESS` value */
	Values LoreStringArrayFFI
	/* Value format/type for each key-value pair */
	Formats LoreMetadataTypeArrayFFI
}

func NewLoreRepositoryMetadataSetArgs(opts LoreRepositoryMetadataSetArgs) (LoreRepositoryMetadataSetArgsFFI, func()) {
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)
	valValues, cleanupValues := NewLoreStringArray(opts.Values)
	valFormats, cleanupFormats := NewLoreMetadataTypeArray(opts.Formats)

	cleanup := func() {
		cleanupKeys()
		cleanupValues()
		cleanupFormats()
	}

	return LoreRepositoryMetadataSetArgsFFI{
		Keys:    valKeys,
		Values:  valValues,
		Formats: valFormats,
	}, cleanup
}

type LoreRepositoryMetadataClearArgs struct {
	/* Keys to clear; empty array clears all user-defined keys */
	Keys []string
}

type LoreRepositoryMetadataClearArgsFFI struct {
	/* Keys to clear; empty array clears all user-defined keys */
	Keys LoreStringArrayFFI
}

func NewLoreRepositoryMetadataClearArgs(opts LoreRepositoryMetadataClearArgs) (LoreRepositoryMetadataClearArgsFFI, func()) {
	valKeys, cleanupKeys := NewLoreStringArray(opts.Keys)

	cleanup := func() {
		cleanupKeys()
	}

	return LoreRepositoryMetadataClearArgsFFI{
		Keys: valKeys,
	}, cleanup
}

type LoreRepositoryInstanceListArgs struct {
	Unused int
}

type LoreRepositoryInstanceListArgsFFI struct {
	Unused int
}

func NewLoreRepositoryInstanceListArgs(opts LoreRepositoryInstanceListArgs) (LoreRepositoryInstanceListArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryInstanceListArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryInstancePruneArgs struct {
	Unused int
}

type LoreRepositoryInstancePruneArgsFFI struct {
	Unused int
}

func NewLoreRepositoryInstancePruneArgs(opts LoreRepositoryInstancePruneArgs) (LoreRepositoryInstancePruneArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryInstancePruneArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryInstanceDeleteArgs struct {
	Unused int
}

type LoreRepositoryInstanceDeleteArgsFFI struct {
	Unused int
}

func NewLoreRepositoryInstanceDeleteArgs(opts LoreRepositoryInstanceDeleteArgs) (LoreRepositoryInstanceDeleteArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryInstanceDeleteArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryInstanceMoveArgs struct {
	/* Target path for the instance. */
	TargetPath string
}

type LoreRepositoryInstanceMoveArgsFFI struct {
	/* Target path for the instance. */
	TargetPath LoreString
}

func NewLoreRepositoryInstanceMoveArgs(opts LoreRepositoryInstanceMoveArgs) (LoreRepositoryInstanceMoveArgsFFI, func()) {
	valTargetPath, cleanupTargetPath := NewLoreString(opts.TargetPath)

	cleanup := func() {
		cleanupTargetPath()
	}

	return LoreRepositoryInstanceMoveArgsFFI{
		TargetPath: valTargetPath,
	}, cleanup
}

type LoreRepositoryInstanceCloneArgs struct {
	/* Path the clone is created at, which must not exist; a relative path is resolved against
	`globals->working_directory`, or the process's working directory where that is empty */
	TargetPath string
	/* Nonzero to copy the instance's files where the clone cannot share their data blocks;
	zero refuses such a clone */
	AllowCopy bool
}

type LoreRepositoryInstanceCloneArgsFFI struct {
	/* Path the clone is created at, which must not exist; a relative path is resolved against
	`globals->working_directory`, or the process's working directory where that is empty */
	TargetPath LoreString
	/* Nonzero to copy the instance's files where the clone cannot share their data blocks;
	zero refuses such a clone */
	AllowCopy uint8
}

func NewLoreRepositoryInstanceCloneArgs(opts LoreRepositoryInstanceCloneArgs) (LoreRepositoryInstanceCloneArgsFFI, func()) {
	valTargetPath, cleanupTargetPath := NewLoreString(opts.TargetPath)
	valAllowCopy, cleanupAllowCopy := Newuint8(opts.AllowCopy)

	cleanup := func() {
		cleanupTargetPath()
		cleanupAllowCopy()
	}

	return LoreRepositoryInstanceCloneArgsFFI{
		TargetPath: valTargetPath,
		AllowCopy:  valAllowCopy,
	}, cleanup
}

type LoreRepositoryUpdatePathArgs struct {
	Unused int
}

type LoreRepositoryUpdatePathArgsFFI struct {
	Unused int
}

func NewLoreRepositoryUpdatePathArgs(opts LoreRepositoryUpdatePathArgs) (LoreRepositoryUpdatePathArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRepositoryUpdatePathArgsFFI{
		Unused: opts.Unused,
	}, cleanup
}

type LoreRepositoryConfigGetArgs struct {
	/* Config key to read (`remote_url` or `identity`) */
	Key string
}

type LoreRepositoryConfigGetArgsFFI struct {
	/* Config key to read (`remote_url` or `identity`) */
	Key LoreString
}

func NewLoreRepositoryConfigGetArgs(opts LoreRepositoryConfigGetArgs) (LoreRepositoryConfigGetArgsFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupKey()
	}

	return LoreRepositoryConfigGetArgsFFI{
		Key: valKey,
	}, cleanup
}

type LoreRevisionTreeLoadArgs struct {
	/* Open storage handle the revision tree is loaded against */
	Store LoreStore
	/* Repository partition the loaded revision belongs to */
	Repository LorePartition
	/* Revision to open; `0` opens an empty tree for an initial commit */
	RevisionHash LoreHash
}

type LoreRevisionTreeLoadArgsFFI struct {
	/* Open storage handle the revision tree is loaded against */
	Store LoreStore
	/* Repository partition the loaded revision belongs to */
	Repository LorePartition
	/* Revision to open; `0` opens an empty tree for an initial commit */
	RevisionHash LoreHash
}

func NewLoreRevisionTreeLoadArgs(opts LoreRevisionTreeLoadArgs) (LoreRevisionTreeLoadArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeLoadArgsFFI{
		Store:        opts.Store,
		Repository:   opts.Repository,
		RevisionHash: opts.RevisionHash,
	}, cleanup
}

type LoreRevisionTreeCloseArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Revision-tree handle to release */
	Handle LoreRevisionTree
	/* Non-zero to release the handle without flushing the stores of a closed storage handle.
	What no flush has written is lost once nothing holds the stores. */
	SkipFlush bool
}

type LoreRevisionTreeCloseArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Revision-tree handle to release */
	Handle LoreRevisionTree
	/* Non-zero to release the handle without flushing the stores of a closed storage handle.
	What no flush has written is lost once nothing holds the stores. */
	SkipFlush uint8
}

func NewLoreRevisionTreeCloseArgs(opts LoreRevisionTreeCloseArgs) (LoreRevisionTreeCloseArgsFFI, func()) {
	valSkipFlush, cleanupSkipFlush := Newuint8(opts.SkipFlush)

	cleanup := func() {
		cleanupSkipFlush()
	}

	return LoreRevisionTreeCloseArgsFFI{
		Id:        opts.Id,
		Handle:    opts.Handle,
		SkipFlush: valSkipFlush,
	}, cleanup
}

type LoreRevisionTreeResolvePathArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to resolve against */
	Handle LoreRevisionTree
	/* UTF-8 path relative to the tree root; empty resolves to the root node */
	Path string
}

type LoreRevisionTreeResolvePathArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to resolve against */
	Handle LoreRevisionTree
	/* UTF-8 path relative to the tree root; empty resolves to the root node */
	Path LoreString
}

func NewLoreRevisionTreeResolvePathArgs(opts LoreRevisionTreeResolvePathArgs) (LoreRevisionTreeResolvePathArgsFFI, func()) {
	valPath, cleanupPath := NewLoreString(opts.Path)

	cleanup := func() {
		cleanupPath()
	}

	return LoreRevisionTreeResolvePathArgsFFI{
		Id:     opts.Id,
		Handle: opts.Handle,
		Path:   valPath,
	}, cleanup
}

type LoreRevisionTreeListChildrenArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Directory node whose children are streamed */
	ParentNodeId uint32
}

type LoreRevisionTreeListChildrenArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Directory node whose children are streamed */
	ParentNodeId uint32
}

func NewLoreRevisionTreeListChildrenArgs(opts LoreRevisionTreeListChildrenArgs) (LoreRevisionTreeListChildrenArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeListChildrenArgsFFI{
		Id:           opts.Id,
		Handle:       opts.Handle,
		ParentNodeId: opts.ParentNodeId,
	}, cleanup
}

type LoreRevisionTreeNodeInfoArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Node whose record is fetched */
	NodeId uint32
}

type LoreRevisionTreeNodeInfoArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Node whose record is fetched */
	NodeId uint32
}

func NewLoreRevisionTreeNodeInfoArgs(opts LoreRevisionTreeNodeInfoArgs) (LoreRevisionTreeNodeInfoArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeNodeInfoArgsFFI{
		Id:     opts.Id,
		Handle: opts.Handle,
		NodeId: opts.NodeId,
	}, cleanup
}

type LoreRevisionTreeInfoArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle whose revision metadata is fetched */
	Handle LoreRevisionTree
}

type LoreRevisionTreeInfoArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle whose revision metadata is fetched */
	Handle LoreRevisionTree
}

func NewLoreRevisionTreeInfoArgs(opts LoreRevisionTreeInfoArgs) (LoreRevisionTreeInfoArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeInfoArgsFFI{
		Id:     opts.Id,
		Handle: opts.Handle,
	}, cleanup
}

type LoreRevisionTreeNodePathArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Node whose full UTF-8 path is reconstructed by walking parents */
	NodeId uint32
}

type LoreRevisionTreeNodePathArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* Node whose full UTF-8 path is reconstructed by walking parents */
	NodeId uint32
}

func NewLoreRevisionTreeNodePathArgs(opts LoreRevisionTreeNodePathArgs) (LoreRevisionTreeNodePathArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeNodePathArgsFFI{
		Id:     opts.Id,
		Handle: opts.Handle,
		NodeId: opts.NodeId,
	}, cleanup
}

type LoreRevisionTreeAddArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to add; each emits its own `ADD_COMPLETE` */
	Entries LoreRevisionTreeAddEntryArray
}

type LoreRevisionTreeAddArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to add; each emits its own `ADD_COMPLETE` */
	Entries LoreRevisionTreeAddEntryArrayFFI
}

func NewLoreRevisionTreeAddArgs(opts LoreRevisionTreeAddArgs) (LoreRevisionTreeAddArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeAddEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeAddArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeDeleteArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Subtrees to remove; each emits its own `DELETE_COMPLETE` */
	Entries LoreRevisionTreeDeleteEntryArray
}

type LoreRevisionTreeDeleteArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Subtrees to remove; each emits its own `DELETE_COMPLETE` */
	Entries LoreRevisionTreeDeleteEntryArrayFFI
}

func NewLoreRevisionTreeDeleteArgs(opts LoreRevisionTreeDeleteArgs) (LoreRevisionTreeDeleteArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeDeleteEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeDeleteArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeModifyArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to rewrite; each emits its own `MODIFY_COMPLETE` */
	Entries LoreRevisionTreeModifyEntryArray
}

type LoreRevisionTreeModifyArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to rewrite; each emits its own `MODIFY_COMPLETE` */
	Entries LoreRevisionTreeModifyEntryArrayFFI
}

func NewLoreRevisionTreeModifyArgs(opts LoreRevisionTreeModifyArgs) (LoreRevisionTreeModifyArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeModifyEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeModifyArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeMoveArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to move; each emits its own `MOVE_COMPLETE` */
	Entries LoreRevisionTreeMoveEntryArray
}

type LoreRevisionTreeMoveArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Nodes to move; each emits its own `MOVE_COMPLETE` */
	Entries LoreRevisionTreeMoveEntryArrayFFI
}

func NewLoreRevisionTreeMoveArgs(opts LoreRevisionTreeMoveArgs) (LoreRevisionTreeMoveArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeMoveEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeMoveArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeMetadataSetArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Pairs to record; each emits its own `METADATA_SET_COMPLETE` */
	Entries LoreRevisionTreeMetadataSetEntryArray
}

type LoreRevisionTreeMetadataSetArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Pairs to record; each emits its own `METADATA_SET_COMPLETE` */
	Entries LoreRevisionTreeMetadataSetEntryArrayFFI
}

func NewLoreRevisionTreeMetadataSetArgs(opts LoreRevisionTreeMetadataSetArgs) (LoreRevisionTreeMetadataSetArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeMetadataSetEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeMetadataSetArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeMetadataGetArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* `0` reads only the revision being built; `1` also falls back to the
	loaded revision for a key the handle has no entry for */
	IncludeRevision bool
	/* Keys to read; a key that resolves emits its own `METADATA_GET_COMPLETE` */
	Entries LoreRevisionTreeMetadataGetEntryArray
}

type LoreRevisionTreeMetadataGetArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to read from */
	Handle LoreRevisionTree
	/* `0` reads only the revision being built; `1` also falls back to the
	loaded revision for a key the handle has no entry for */
	IncludeRevision uint8
	/* Keys to read; a key that resolves emits its own `METADATA_GET_COMPLETE` */
	Entries LoreRevisionTreeMetadataGetEntryArrayFFI
}

func NewLoreRevisionTreeMetadataGetArgs(opts LoreRevisionTreeMetadataGetArgs) (LoreRevisionTreeMetadataGetArgsFFI, func()) {
	valIncludeRevision, cleanupIncludeRevision := Newuint8(opts.IncludeRevision)
	valEntries, cleanupEntries := NewLoreRevisionTreeMetadataGetEntryArray(opts.Entries)

	cleanup := func() {
		cleanupIncludeRevision()
		cleanupEntries()
	}

	return LoreRevisionTreeMetadataGetArgsFFI{
		BatchId:         opts.BatchId,
		Handle:          opts.Handle,
		IncludeRevision: valIncludeRevision,
		Entries:         valEntries,
	}, cleanup
}

type LoreRevisionTreeMetadataClearArgs struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Keys to remove; each emits its own `METADATA_CLEAR_COMPLETE` */
	Entries LoreRevisionTreeMetadataClearEntryArray
}

type LoreRevisionTreeMetadataClearArgsFFI struct {
	/* Caller-chosen id echoed back as `batch_id` on `BATCH_COMPLETE` */
	BatchId uint64
	/* Loaded revision-tree handle to mutate */
	Handle LoreRevisionTree
	/* Keys to remove; each emits its own `METADATA_CLEAR_COMPLETE` */
	Entries LoreRevisionTreeMetadataClearEntryArrayFFI
}

func NewLoreRevisionTreeMetadataClearArgs(opts LoreRevisionTreeMetadataClearArgs) (LoreRevisionTreeMetadataClearArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionTreeMetadataClearEntryArray(opts.Entries)

	cleanup := func() {
		cleanupEntries()
	}

	return LoreRevisionTreeMetadataClearArgsFFI{
		BatchId: opts.BatchId,
		Handle:  opts.Handle,
		Entries: valEntries,
	}, cleanup
}

type LoreRevisionTreeCommitArgs struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to freeze and commit */
	Handle LoreRevisionTree
	/* Commit tuneables: the upload and a merge revision's second parent */
	Options LoreRevisionTreeCommitOptions
}

type LoreRevisionTreeCommitArgsFFI struct {
	/* Per-call correlation id echoed back in events */
	Id uint64
	/* Loaded revision-tree handle to freeze and commit */
	Handle LoreRevisionTree
	/* Commit tuneables: the upload and a merge revision's second parent */
	Options LoreRevisionTreeCommitOptions
}

func NewLoreRevisionTreeCommitArgs(opts LoreRevisionTreeCommitArgs) (LoreRevisionTreeCommitArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionTreeCommitArgsFFI{
		Id:      opts.Id,
		Handle:  opts.Handle,
		Options: opts.Options,
	}, cleanup
}

type LoreRevisionGraphRevisionResolveArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the revision is resolved in */
	Repository LorePartition
	/* The revision to resolve */
	Revision LoreRevisionIdentifier
}

type LoreRevisionGraphRevisionResolveArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the revision is resolved in */
	Repository LorePartition
	/* The revision to resolve */
	Revision LoreRevisionIdentifier
}

func NewLoreRevisionGraphRevisionResolveArgs(opts LoreRevisionGraphRevisionResolveArgs) (LoreRevisionGraphRevisionResolveArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionGraphRevisionResolveArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Revision:   opts.Revision,
	}, cleanup
}

type LoreRevisionGraphBranchResolveArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is resolved in */
	Repository LorePartition
	/* Name of the branch to resolve, compared regardless of case. A branch whose id an older
	version derived from its name, and that no name maps to, is found only by that name as
	given. */
	Name string
}

type LoreRevisionGraphBranchResolveArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is resolved in */
	Repository LorePartition
	/* Name of the branch to resolve, compared regardless of case. A branch whose id an older
	version derived from its name, and that no name maps to, is found only by that name as
	given. */
	Name LoreString
}

func NewLoreRevisionGraphBranchResolveArgs(opts LoreRevisionGraphBranchResolveArgs) (LoreRevisionGraphBranchResolveArgsFFI, func()) {
	valName, cleanupName := NewLoreString(opts.Name)

	cleanup := func() {
		cleanupName()
	}

	return LoreRevisionGraphBranchResolveArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Name:       valName,
	}, cleanup
}

type LoreRevisionGraphBranchListArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository whose branches are listed */
	Repository LorePartition
	/* Non-zero to list archived branches too, each with the latest revision it kept when it was
	archived */
	IncludeArchived bool
	/* When non-empty, lists only the branches whose creator equals it exactly, compared
	case-sensitively */
	Creator string
}

type LoreRevisionGraphBranchListArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository whose branches are listed */
	Repository LorePartition
	/* Non-zero to list archived branches too, each with the latest revision it kept when it was
	archived */
	IncludeArchived uint8
	/* When non-empty, lists only the branches whose creator equals it exactly, compared
	case-sensitively */
	Creator LoreString
}

func NewLoreRevisionGraphBranchListArgs(opts LoreRevisionGraphBranchListArgs) (LoreRevisionGraphBranchListArgsFFI, func()) {
	valIncludeArchived, cleanupIncludeArchived := Newuint8(opts.IncludeArchived)
	valCreator, cleanupCreator := NewLoreString(opts.Creator)

	cleanup := func() {
		cleanupIncludeArchived()
		cleanupCreator()
	}

	return LoreRevisionGraphBranchListArgsFFI{
		Id:              opts.Id,
		Store:           opts.Store,
		Repository:      opts.Repository,
		IncludeArchived: valIncludeArchived,
		Creator:         valCreator,
	}, cleanup
}

type LoreRevisionGraphBranchMetadataGetArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is in */
	Repository LorePartition
	/* Branch whose metadata is read. Not zero. */
	Branch LoreBranchId
	/* Key of the one entry to report, or empty to report every entry a record can carry; the
	others are left out, with one `LORE_EVENT_LOG` warning from each location that leaves any
	out */
	Key string
}

type LoreRevisionGraphBranchMetadataGetArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is in */
	Repository LorePartition
	/* Branch whose metadata is read. Not zero. */
	Branch LoreBranchId
	/* Key of the one entry to report, or empty to report every entry a record can carry; the
	others are left out, with one `LORE_EVENT_LOG` warning from each location that leaves any
	out */
	Key LoreString
}

func NewLoreRevisionGraphBranchMetadataGetArgs(opts LoreRevisionGraphBranchMetadataGetArgs) (LoreRevisionGraphBranchMetadataGetArgsFFI, func()) {
	valKey, cleanupKey := NewLoreString(opts.Key)

	cleanup := func() {
		cleanupKey()
	}

	return LoreRevisionGraphBranchMetadataGetArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Branch:     opts.Branch,
		Key:        valKey,
	}, cleanup
}

type LoreRevisionGraphBranchMetadataSetArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is in */
	Repository LorePartition
	/* Branch whose metadata is edited. Not zero. */
	Branch LoreBranchId
	/* Entries to set, each replacing the value its key holds */
	Entries LoreRevisionGraphBranchMetadataEntryArray
	/* Keys to remove. A key the metadata lacks is passed over. */
	Remove []string
}

type LoreRevisionGraphBranchMetadataSetArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is in */
	Repository LorePartition
	/* Branch whose metadata is edited. Not zero. */
	Branch LoreBranchId
	/* Entries to set, each replacing the value its key holds */
	Entries LoreRevisionGraphBranchMetadataEntryArrayFFI
	/* Keys to remove. A key the metadata lacks is passed over. */
	Remove LoreStringArrayFFI
}

func NewLoreRevisionGraphBranchMetadataSetArgs(opts LoreRevisionGraphBranchMetadataSetArgs) (LoreRevisionGraphBranchMetadataSetArgsFFI, func()) {
	valEntries, cleanupEntries := NewLoreRevisionGraphBranchMetadataEntryArray(opts.Entries)
	valRemove, cleanupRemove := NewLoreStringArray(opts.Remove)

	cleanup := func() {
		cleanupEntries()
		cleanupRemove()
	}

	return LoreRevisionGraphBranchMetadataSetArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Branch:     opts.Branch,
		Entries:    valEntries,
		Remove:     valRemove,
	}, cleanup
}

type LoreRevisionGraphBranchCreateArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is created in */
	Repository LorePartition
	/* Name of the new branch: not empty, at most 1000 bytes, and not a branch id. No live branch
	may hold it, compared regardless of case. */
	Name string
	/* Category of the new branch, at most 1000 bytes. Empty means the default category. */
	Category string
	/* The revision the new branch starts at. A hash makes the revision's own branch the parent,
	and a branch makes that branch the parent, at its latest or at the revision number given. */
	From LoreRevisionIdentifier
	/* The id of the scope the new branch is created in, which the remote must hold live. Zero
	names none, and the remote has the branch inherit its scope. A call that names a scope must
	create the branch at the remote. */
	Scope LoreScopeId
}

type LoreRevisionGraphBranchCreateArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is created in */
	Repository LorePartition
	/* Name of the new branch: not empty, at most 1000 bytes, and not a branch id. No live branch
	may hold it, compared regardless of case. */
	Name LoreString
	/* Category of the new branch, at most 1000 bytes. Empty means the default category. */
	Category LoreString
	/* The revision the new branch starts at. A hash makes the revision's own branch the parent,
	and a branch makes that branch the parent, at its latest or at the revision number given. */
	From LoreRevisionIdentifier
	/* The id of the scope the new branch is created in, which the remote must hold live. Zero
	names none, and the remote has the branch inherit its scope. A call that names a scope must
	create the branch at the remote. */
	Scope LoreScopeId
}

func NewLoreRevisionGraphBranchCreateArgs(opts LoreRevisionGraphBranchCreateArgs) (LoreRevisionGraphBranchCreateArgsFFI, func()) {
	valName, cleanupName := NewLoreString(opts.Name)
	valCategory, cleanupCategory := NewLoreString(opts.Category)

	cleanup := func() {
		cleanupName()
		cleanupCategory()
	}

	return LoreRevisionGraphBranchCreateArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Name:       valName,
		Category:   valCategory,
		From:       opts.From,
		Scope:      opts.Scope,
	}, cleanup
}

type LoreRevisionGraphBranchArchiveArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is archived in */
	Repository LorePartition
	/* Branch to archive. Not zero. */
	Branch LoreBranchId
}

type LoreRevisionGraphBranchArchiveArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is archived in */
	Repository LorePartition
	/* Branch to archive. Not zero. */
	Branch LoreBranchId
}

func NewLoreRevisionGraphBranchArchiveArgs(opts LoreRevisionGraphBranchArchiveArgs) (LoreRevisionGraphBranchArchiveArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionGraphBranchArchiveArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Branch:     opts.Branch,
	}, cleanup
}

type LoreRevisionGraphBranchSyncArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is synced in */
	Repository LorePartition
	/* Branch whose local latest the call syncs. Not zero. */
	Branch LoreBranchId
	/* The revision to sync the local latest to: a revision on the branch, the branch point the
	branch starts from, or a revision number on the branch or its latest. All zero names the
	branch's latest. */
	Target LoreRevisionIdentifier
	/* How the call syncs */
	Options LoreRevisionGraphBranchSyncOptions
}

type LoreRevisionGraphBranchSyncArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is synced in */
	Repository LorePartition
	/* Branch whose local latest the call syncs. Not zero. */
	Branch LoreBranchId
	/* The revision to sync the local latest to: a revision on the branch, the branch point the
	branch starts from, or a revision number on the branch or its latest. All zero names the
	branch's latest. */
	Target LoreRevisionIdentifier
	/* How the call syncs */
	Options LoreRevisionGraphBranchSyncOptions
}

func NewLoreRevisionGraphBranchSyncArgs(opts LoreRevisionGraphBranchSyncArgs) (LoreRevisionGraphBranchSyncArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionGraphBranchSyncArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Branch:     opts.Branch,
		Target:     opts.Target,
		Options:    opts.Options,
	}, cleanup
}

type LoreRevisionGraphBranchPushArgs struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is pushed in */
	Repository LorePartition
	/* Branch whose local history the call publishes. Not zero. */
	Branch LoreBranchId
	/* How the call pushes */
	Options LoreRevisionGraphBranchPushOptions
}

type LoreRevisionGraphBranchPushArgsFFI struct {
	/* Caller-chosen id echoed back in every event this surface defines for the call. Separate
	from `globals.correlation_id`. */
	Id uint64
	/* Open storage handle the call reaches the repository through */
	Store LoreStore
	/* Repository the branch is pushed in */
	Repository LorePartition
	/* Branch whose local history the call publishes. Not zero. */
	Branch LoreBranchId
	/* How the call pushes */
	Options LoreRevisionGraphBranchPushOptions
}

func NewLoreRevisionGraphBranchPushArgs(opts LoreRevisionGraphBranchPushArgs) (LoreRevisionGraphBranchPushArgsFFI, func()) {

	cleanup := func() {
	}

	return LoreRevisionGraphBranchPushArgsFFI{
		Id:         opts.Id,
		Store:      opts.Store,
		Repository: opts.Repository,
		Branch:     opts.Branch,
		Options:    opts.Options,
	}, cleanup
}
