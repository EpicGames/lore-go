// Copyright Epic Games, Inc. All Rights Reserved.

package types

type LoreMetadataType int32

const (
	LoreMetadataType_ADDRESS LoreMetadataType = 1
	LoreMetadataType_BOOLEAN LoreMetadataType = 2
	LoreMetadataType_CONTEXT LoreMetadataType = 3
	LoreMetadataType_HASH    LoreMetadataType = 4
	LoreMetadataType_NUMERIC LoreMetadataType = 5
	LoreMetadataType_STRING  LoreMetadataType = 6
	LoreMetadataType_BINARY  LoreMetadataType = 255
)

type LoreLogLevel int32

const (
	LoreLogLevel_NONE  LoreLogLevel = 0
	LoreLogLevel_TRACE LoreLogLevel = 1
	LoreLogLevel_DEBUG LoreLogLevel = 2
	LoreLogLevel_INFO  LoreLogLevel = 3
	LoreLogLevel_WARN  LoreLogLevel = 4
	LoreLogLevel_ERROR LoreLogLevel = 5
)

type LoreBranchLocation int32

const (
	LoreBranchLocation_LOCAL  LoreBranchLocation = 0
	LoreBranchLocation_REMOTE LoreBranchLocation = 1
)

type LoreFileAction int32

const (
	LoreFileAction_KEEP   LoreFileAction = 0
	LoreFileAction_ADD    LoreFileAction = 1
	LoreFileAction_DELETE LoreFileAction = 2
	LoreFileAction_MOVE   LoreFileAction = 3
	LoreFileAction_COPY   LoreFileAction = 4
)

type LoreLinkStagedState int32

const (
	LoreLinkStagedState_NONE     LoreLinkStagedState = 0
	LoreLinkStagedState_ADDED    LoreLinkStagedState = 1
	LoreLinkStagedState_REMOVED  LoreLinkStagedState = 2
	LoreLinkStagedState_MODIFIED LoreLinkStagedState = 3
)

type LoreRepositoryInstanceVfs int32

const (
	LoreRepositoryInstanceVfs_UNKNOWN    LoreRepositoryInstanceVfs = 0
	LoreRepositoryInstanceVfs_NONE       LoreRepositoryInstanceVfs = 1
	LoreRepositoryInstanceVfs_SWFS       LoreRepositoryInstanceVfs = 2
	LoreRepositoryInstanceVfs_FUSE       LoreRepositoryInstanceVfs = 3
	LoreRepositoryInstanceVfs_UNREADABLE LoreRepositoryInstanceVfs = 4
)

type LoreRepositoryInstanceMountState int32

const (
	LoreRepositoryInstanceMountState_UNKNOWN     LoreRepositoryInstanceMountState = 0
	LoreRepositoryInstanceMountState_MOUNTED     LoreRepositoryInstanceMountState = 1
	LoreRepositoryInstanceMountState_NOT_MOUNTED LoreRepositoryInstanceMountState = 2
)

type LoreNodeType int32

const (
	LoreNodeType_DIRECTORY LoreNodeType = 0
	LoreNodeType_FILE      LoreNodeType = 1
	LoreNodeType_LINK      LoreNodeType = 2
)

type LoreRevisionResolveTarget int32

const (
	LoreRevisionResolveTarget_NUMBER    LoreRevisionResolveTarget = 1
	LoreRevisionResolveTarget_LATEST    LoreRevisionResolveTarget = 2
	LoreRevisionResolveTarget_SIGNATURE LoreRevisionResolveTarget = 3
)

type LoreErrorCode int32

const (
	LoreErrorCode_NONE                         LoreErrorCode = 0
	LoreErrorCode_INVALID_ARGUMENTS            LoreErrorCode = 3
	LoreErrorCode_INVALID_PATH                 LoreErrorCode = 4
	LoreErrorCode_INVALID_ADDRESS              LoreErrorCode = 5
	LoreErrorCode_NOT_A_LINK                   LoreErrorCode = 6
	LoreErrorCode_NOT_A_LAYER                  LoreErrorCode = 7
	LoreErrorCode_INVALID_NODE_HIERARCHY       LoreErrorCode = 8
	LoreErrorCode_NOT_SUPPORTED                LoreErrorCode = 9
	LoreErrorCode_NOT_AUTHENTICATED            LoreErrorCode = 16
	LoreErrorCode_NOT_AUTHORIZED               LoreErrorCode = 17
	LoreErrorCode_TOKEN_NOT_FOUND              LoreErrorCode = 18
	LoreErrorCode_WRITE_REQUIRED               LoreErrorCode = 19
	LoreErrorCode_DISCONNECTED                 LoreErrorCode = 28
	LoreErrorCode_NOT_CONNECTED                LoreErrorCode = 29
	LoreErrorCode_MAINTENANCE                  LoreErrorCode = 30
	LoreErrorCode_SLOW_DOWN                    LoreErrorCode = 31
	LoreErrorCode_SERVICE_UNAVAILABLE          LoreErrorCode = 32
	LoreErrorCode_CANCELLED                    LoreErrorCode = 33
	LoreErrorCode_NOTHING_STAGED               LoreErrorCode = 40
	LoreErrorCode_BRANCH_ADVANCED              LoreErrorCode = 41
	LoreErrorCode_DIVERGENT                    LoreErrorCode = 42
	LoreErrorCode_CONFLICT                     LoreErrorCode = 43
	LoreErrorCode_LOCAL_MODIFICATIONS          LoreErrorCode = 44
	LoreErrorCode_LOCK_NOT_OWNED               LoreErrorCode = 45
	LoreErrorCode_IDENTICAL_METADATA           LoreErrorCode = 46
	LoreErrorCode_DELETE_PROTECTED             LoreErrorCode = 47
	LoreErrorCode_DELETE_CURRENT               LoreErrorCode = 48
	LoreErrorCode_DELETE_DEFAULT               LoreErrorCode = 49
	LoreErrorCode_MOUNTS_BUSY                  LoreErrorCode = 51
	LoreErrorCode_LINK_DIVERGENT               LoreErrorCode = 52
	LoreErrorCode_LINK_PINS_DIVERGE            LoreErrorCode = 53
	LoreErrorCode_REPOSITORY_RENAME_INCOMPLETE LoreErrorCode = 54
	LoreErrorCode_WOULD_BLOCK                  LoreErrorCode = 55
	LoreErrorCode_ALREADY_LINKED               LoreErrorCode = 56
	LoreErrorCode_BRANCH_ALREADY_EXISTS        LoreErrorCode = 57
	LoreErrorCode_REPOSITORY_ALREADY_EXISTS    LoreErrorCode = 58
	LoreErrorCode_ALREADY_EXISTS               LoreErrorCode = 59
	LoreErrorCode_NOT_FOUND                    LoreErrorCode = 79
	LoreErrorCode_ADDRESS_NOT_FOUND            LoreErrorCode = 80
	LoreErrorCode_PAYLOAD_NOT_FOUND            LoreErrorCode = 81
	LoreErrorCode_FILE_NOT_FOUND               LoreErrorCode = 82
	LoreErrorCode_NODE_NOT_FOUND               LoreErrorCode = 83
	LoreErrorCode_LINK_NOT_FOUND               LoreErrorCode = 84
	LoreErrorCode_LINK_PATH_NOT_FOUND          LoreErrorCode = 85
	LoreErrorCode_LAYER_NOT_FOUND              LoreErrorCode = 86
	LoreErrorCode_BRANCH_NOT_FOUND             LoreErrorCode = 87
	LoreErrorCode_REVISION_NOT_FOUND           LoreErrorCode = 88
	LoreErrorCode_REPOSITORY_NOT_FOUND         LoreErrorCode = 89
	LoreErrorCode_SHARED_STORE_NOT_FOUND       LoreErrorCode = 90
	LoreErrorCode_LOCK_NOT_FOUND               LoreErrorCode = 91
	LoreErrorCode_PLUGIN_NOT_FOUND             LoreErrorCode = 92
	LoreErrorCode_MISSING_IDENTITY             LoreErrorCode = 110
	LoreErrorCode_NO_REMOTE                    LoreErrorCode = 111
	LoreErrorCode_PLUGIN_CONFIG_ERROR          LoreErrorCode = 112
	LoreErrorCode_PLUGIN_INIT_ERROR            LoreErrorCode = 113
	LoreErrorCode_OVERSIZED                    LoreErrorCode = 118
	LoreErrorCode_MAX_HISTORY_SEARCH_DEPTH     LoreErrorCode = 119
	LoreErrorCode_INEFFICIENT_COMPRESSION      LoreErrorCode = 120
	LoreErrorCode_SHUT_DOWN                    LoreErrorCode = 193
	LoreErrorCode_CALLS_STILL_RUNNING          LoreErrorCode = 194
	LoreErrorCode_SHUT_DOWN_IN_CALLBACK        LoreErrorCode = 195
	LoreErrorCode_INTERNAL                     LoreErrorCode = -1
)

type LoreExternalRootState int32

const (
	LoreExternalRootState_AVAILABLE   LoreExternalRootState = 0
	LoreExternalRootState_UNAVAILABLE LoreExternalRootState = 1
	LoreExternalRootState_INTERRUPTED LoreExternalRootState = 2
)

type LoreFileAuditOutcome int32

const (
	LoreFileAuditOutcome_ATTRIBUTED          LoreFileAuditOutcome = 0
	LoreFileAuditOutcome_UNCOMMITTED         LoreFileAuditOutcome = 1
	LoreFileAuditOutcome_BUDGET_EXHAUSTED    LoreFileAuditOutcome = 2
	LoreFileAuditOutcome_OBLITERATED         LoreFileAuditOutcome = 3
	LoreFileAuditOutcome_BINARY_IN_HISTORY   LoreFileAuditOutcome = 4
	LoreFileAuditOutcome_LINK_UNAVAILABLE    LoreFileAuditOutcome = 5
	LoreFileAuditOutcome_CONTENT_UNAVAILABLE LoreFileAuditOutcome = 6
	LoreFileAuditOutcome_UNRESOLVED          LoreFileAuditOutcome = 7
)

type LoreRepositoryInstanceDeletePhase int32

const (
	LoreRepositoryInstanceDeletePhase_UNMOUNTING     LoreRepositoryInstanceDeletePhase = 0
	LoreRepositoryInstanceDeletePhase_DEREGISTERING  LoreRepositoryInstanceDeletePhase = 1
	LoreRepositoryInstanceDeletePhase_DELETING_FILES LoreRepositoryInstanceDeletePhase = 2
)

type LoreRepositoryInstanceCloneMethod int32

const (
	LoreRepositoryInstanceCloneMethod_SHARES_BLOCKS LoreRepositoryInstanceCloneMethod = 0
	LoreRepositoryInstanceCloneMethod_COPIES_BYTES  LoreRepositoryInstanceCloneMethod = 1
	LoreRepositoryInstanceCloneMethod_UNSUPPORTED   LoreRepositoryInstanceCloneMethod = 2
)

type LoreRepositoryInstanceClonePhase int32

const (
	LoreRepositoryInstanceClonePhase_REMOVING_LEFTOVER LoreRepositoryInstanceClonePhase = 0
	LoreRepositoryInstanceClonePhase_WRITING_RECORDS   LoreRepositoryInstanceClonePhase = 1
	LoreRepositoryInstanceClonePhase_COPYING           LoreRepositoryInstanceClonePhase = 2
	LoreRepositoryInstanceClonePhase_REGISTERING       LoreRepositoryInstanceClonePhase = 3
)

type LoreLinkPinResolution int32

const (
	LoreLinkPinResolution_MINE   LoreLinkPinResolution = 0
	LoreLinkPinResolution_THEIRS LoreLinkPinResolution = 1
)

type LoreUnmergeableSource int32

const (
	LoreUnmergeableSource_NEITHER          LoreUnmergeableSource = 0
	LoreUnmergeableSource_FILE             LoreUnmergeableSource = 1
	LoreUnmergeableSource_EXTENSION_LIST   LoreUnmergeableSource = 2
	LoreUnmergeableSource_LIST_UNAVAILABLE LoreUnmergeableSource = 3
)

type LoreAuthMode int32

const (
	LoreAuthMode_AUTO LoreAuthMode = 0
	LoreAuthMode_GRPC LoreAuthMode = 1
	LoreAuthMode_OIDC LoreAuthMode = 2
)

type LoreUnmergeableDecision int32

const (
	LoreUnmergeableDecision_UNMERGEABLE LoreUnmergeableDecision = 1
	LoreUnmergeableDecision_MERGEABLE   LoreUnmergeableDecision = 2
	LoreUnmergeableDecision_AUTO        LoreUnmergeableDecision = 3
)

type LoreVfsType int32

const (
	LoreVfsType_NONE    LoreVfsType = 0
	LoreVfsType_DEFAULT LoreVfsType = 1
	LoreVfsType_SWFS    LoreVfsType = 2
	LoreVfsType_FUSE    LoreVfsType = 3
)

type LoreSharedStoreMode int32

const (
	LoreSharedStoreMode_INHERIT  LoreSharedStoreMode = 0
	LoreSharedStoreMode_ENABLED  LoreSharedStoreMode = 1
	LoreSharedStoreMode_DISABLED LoreSharedStoreMode = 2
)

type LoreKeyType int32

const (
	LoreKeyType_UNTYPED               LoreKeyType = 0
	LoreKeyType_BRANCH_METADATA       LoreKeyType = 1
	LoreKeyType_BRANCH_ID             LoreKeyType = 2
	LoreKeyType_BRANCH_LATEST_POINTER LoreKeyType = 3
	LoreKeyType_REPOSITORY_METADATA   LoreKeyType = 4
	LoreKeyType_REPOSITORY_ID         LoreKeyType = 5
	LoreKeyType_INSTANCE              LoreKeyType = 6
	LoreKeyType_RESOLVE               LoreKeyType = 7
	LoreKeyType_SCOPE_METADATA        LoreKeyType = 8
	LoreKeyType_SCOPE_ID              LoreKeyType = 9
)

type LoreNodeStagedAction int32

const (
	LoreNodeStagedAction_NONE   LoreNodeStagedAction = 0
	LoreNodeStagedAction_ADD    LoreNodeStagedAction = 1
	LoreNodeStagedAction_MODIFY LoreNodeStagedAction = 2
	LoreNodeStagedAction_DELETE LoreNodeStagedAction = 3
	LoreNodeStagedAction_MOVE   LoreNodeStagedAction = 4
	LoreNodeStagedAction_COPY   LoreNodeStagedAction = 5
)

type LoreCompressionMode int32

const (
	LoreCompressionMode_NOT_SPECIFIED  LoreCompressionMode = 0
	LoreCompressionMode_NO_COMPRESSION LoreCompressionMode = 1
	LoreCompressionMode_LZ4            LoreCompressionMode = 2
	LoreCompressionMode_OODLE          LoreCompressionMode = 3
	LoreCompressionMode_ZSTD           LoreCompressionMode = 4
)

type LoreEventTag int32

const (
	LoreEventTag_PROGRESS                                       LoreEventTag = 0
	LoreEventTag_COMPLETE                                       LoreEventTag = 2
	LoreEventTag_METADATA                                       LoreEventTag = 3
	LoreEventTag_LOG                                            LoreEventTag = 4
	LoreEventTag_END                                            LoreEventTag = 5
	LoreEventTag_MAINTENANCE                                    LoreEventTag = 6
	LoreEventTag_AUTH_URL                                       LoreEventTag = 7
	LoreEventTag_AUTH_USER_INFO                                 LoreEventTag = 8
	LoreEventTag_AUTH_USER_TOKEN                                LoreEventTag = 9
	LoreEventTag_AUTH_IDENTITY                                  LoreEventTag = 10
	LoreEventTag_BRANCH_CREATE                                  LoreEventTag = 11
	LoreEventTag_BRANCH_MULTIPLE_INSTANCE                       LoreEventTag = 12
	LoreEventTag_BRANCH_ARCHIVE                                 LoreEventTag = 13
	LoreEventTag_BRANCH_LIST_BEGIN                              LoreEventTag = 14
	LoreEventTag_BRANCH_LIST_ENTRY                              LoreEventTag = 15
	LoreEventTag_BRANCH_LIST_END                                LoreEventTag = 16
	LoreEventTag_BRANCH_MERGE_ABORT_BEGIN                       LoreEventTag = 17
	LoreEventTag_BRANCH_MERGE_ABORT_END                         LoreEventTag = 18
	LoreEventTag_BRANCH_INFO                                    LoreEventTag = 19
	LoreEventTag_BRANCH_DIFF_BEGIN                              LoreEventTag = 20
	LoreEventTag_BRANCH_DIFF_CHANGE_BEGIN                       LoreEventTag = 21
	LoreEventTag_BRANCH_DIFF_CHANGE                             LoreEventTag = 22
	LoreEventTag_BRANCH_DIFF_CHANGE_END                         LoreEventTag = 23
	LoreEventTag_BRANCH_DIFF_CONFLICT_BEGIN                     LoreEventTag = 24
	LoreEventTag_BRANCH_DIFF_CONFLICT                           LoreEventTag = 25
	LoreEventTag_BRANCH_DIFF_CONFLICT_END                       LoreEventTag = 26
	LoreEventTag_BRANCH_DIFF_END                                LoreEventTag = 27
	LoreEventTag_BRANCH_LATEST_LIST_ENTRY                       LoreEventTag = 28
	LoreEventTag_BRANCH_MERGE_CONFLICT_FILE                     LoreEventTag = 29
	LoreEventTag_BRANCH_MERGE_LINK_SKIPPED                      LoreEventTag = 30
	LoreEventTag_BRANCH_MERGE_UNRESOLVE_FILE                    LoreEventTag = 31
	LoreEventTag_BRANCH_MERGE_UNRESOLVE_REVISION                LoreEventTag = 32
	LoreEventTag_BRANCH_MERGE_INTO_FILE_BEGIN                   LoreEventTag = 33
	LoreEventTag_BRANCH_MERGE_INTO_FILE                         LoreEventTag = 34
	LoreEventTag_BRANCH_MERGE_INTO_FILE_END                     LoreEventTag = 35
	LoreEventTag_BRANCH_MERGE_INTO_FRAGMENT_BEGIN               LoreEventTag = 36
	LoreEventTag_BRANCH_MERGE_INTO_FRAGMENT_PROGRESS            LoreEventTag = 37
	LoreEventTag_BRANCH_MERGE_INTO_FRAGMENT_END                 LoreEventTag = 38
	LoreEventTag_BRANCH_MERGE_INTO_REVISION                     LoreEventTag = 39
	LoreEventTag_BRANCH_MERGE_INTO_SYNC_BEGIN                   LoreEventTag = 40
	LoreEventTag_BRANCH_MERGE_INTO_SYNC_END                     LoreEventTag = 41
	LoreEventTag_BRANCH_MERGE_RESOLVE_FILE                      LoreEventTag = 42
	LoreEventTag_BRANCH_MERGE_RESOLVE_REVISION                  LoreEventTag = 43
	LoreEventTag_BRANCH_MERGE_START_BEGIN                       LoreEventTag = 44
	LoreEventTag_BRANCH_MERGE_START_END                         LoreEventTag = 45
	LoreEventTag_CHERRY_PICK_START_BEGIN                        LoreEventTag = 46
	LoreEventTag_CHERRY_PICK_START_END                          LoreEventTag = 47
	LoreEventTag_CHERRY_PICK_ABORT_BEGIN                        LoreEventTag = 48
	LoreEventTag_CHERRY_PICK_ABORT_END                          LoreEventTag = 49
	LoreEventTag_CHERRY_PICK_CONFLICT_FILE                      LoreEventTag = 50
	LoreEventTag_CHERRY_PICK_UNRESOLVE_FILE                     LoreEventTag = 51
	LoreEventTag_CHERRY_PICK_UNRESOLVE_REVISION                 LoreEventTag = 52
	LoreEventTag_CHERRY_PICK_RESOLVE_FILE                       LoreEventTag = 53
	LoreEventTag_CHERRY_PICK_RESOLVE_REVISION                   LoreEventTag = 54
	LoreEventTag_REVERT_START_BEGIN                             LoreEventTag = 55
	LoreEventTag_REVERT_START_END                               LoreEventTag = 56
	LoreEventTag_REVERT_ABORT_BEGIN                             LoreEventTag = 57
	LoreEventTag_REVERT_ABORT_END                               LoreEventTag = 58
	LoreEventTag_REVERT_RESOLVE_FILE                            LoreEventTag = 59
	LoreEventTag_REVERT_RESOLVE_REVISION                        LoreEventTag = 60
	LoreEventTag_REVERT_CONFLICT_FILE                           LoreEventTag = 61
	LoreEventTag_REVERT_UNRESOLVE_FILE                          LoreEventTag = 62
	LoreEventTag_REVERT_UNRESOLVE_REVISION                      LoreEventTag = 63
	LoreEventTag_BRANCH_PROTECT                                 LoreEventTag = 64
	LoreEventTag_BRANCH_PUSH                                    LoreEventTag = 65
	LoreEventTag_BRANCH_PUSH_REVISION_UPDATE_BEGIN              LoreEventTag = 66
	LoreEventTag_BRANCH_PUSH_REVISION_UPDATE_END                LoreEventTag = 67
	LoreEventTag_BRANCH_PUSH_FRAGMENT_BEGIN                     LoreEventTag = 68
	LoreEventTag_BRANCH_PUSH_FRAGMENT_PROGRESS                  LoreEventTag = 69
	LoreEventTag_BRANCH_PUSH_FRAGMENT_END                       LoreEventTag = 70
	LoreEventTag_BRANCH_PUSH_BRANCH_CREATE_BEGIN                LoreEventTag = 71
	LoreEventTag_BRANCH_PUSH_BRANCH_CREATE_END                  LoreEventTag = 72
	LoreEventTag_BRANCH_PUSH_REVISION_PUSH_BEGIN                LoreEventTag = 73
	LoreEventTag_BRANCH_PUSH_REVISION_PUSH_UPDATE               LoreEventTag = 74
	LoreEventTag_BRANCH_PUSH_REVISION_PUSH_END                  LoreEventTag = 75
	LoreEventTag_BRANCH_RESET                                   LoreEventTag = 76
	LoreEventTag_BRANCH_SWITCH_BEGIN                            LoreEventTag = 77
	LoreEventTag_BRANCH_SWITCH_END                              LoreEventTag = 78
	LoreEventTag_BRANCH_UNPROTECT                               LoreEventTag = 79
	LoreEventTag_FILE_INFO                                      LoreEventTag = 80
	LoreEventTag_FILE_DIFF                                      LoreEventTag = 81
	LoreEventTag_FILE_HASH                                      LoreEventTag = 82
	LoreEventTag_FILE_HISTORY                                   LoreEventTag = 83
	LoreEventTag_FILE_WRITE                                     LoreEventTag = 84
	LoreEventTag_FILE_OBLITERATE                                LoreEventTag = 85
	LoreEventTag_FILE_DUMP                                      LoreEventTag = 86
	LoreEventTag_FILE_DEPENDENCY_ADD_BEGIN                      LoreEventTag = 87
	LoreEventTag_FILE_DEPENDENCY_ADD_ENTRY                      LoreEventTag = 88
	LoreEventTag_FILE_DEPENDENCY_ADD_END                        LoreEventTag = 89
	LoreEventTag_FILE_DEPENDENCY_REMOVE_BEGIN                   LoreEventTag = 90
	LoreEventTag_FILE_DEPENDENCY_REMOVE_ENTRY                   LoreEventTag = 91
	LoreEventTag_FILE_DEPENDENCY_REMOVE_END                     LoreEventTag = 92
	LoreEventTag_FILE_DEPENDENCY_LIST_BEGIN                     LoreEventTag = 93
	LoreEventTag_FILE_DEPENDENCY_LIST_FILE                      LoreEventTag = 94
	LoreEventTag_FILE_DEPENDENCY_LIST_ENTRY                     LoreEventTag = 95
	LoreEventTag_FILE_DEPENDENCY_LIST_FILE_END                  LoreEventTag = 96
	LoreEventTag_FILE_DEPENDENCY_LIST_END                       LoreEventTag = 97
	LoreEventTag_FILE_RESET_BEGIN                               LoreEventTag = 98
	LoreEventTag_FILE_RESET_PROGRESS                            LoreEventTag = 99
	LoreEventTag_FILE_RESET_END                                 LoreEventTag = 100
	LoreEventTag_FILE_RESET_FILE                                LoreEventTag = 101
	LoreEventTag_FILTER_EXCLUDE                                 LoreEventTag = 102
	LoreEventTag_FILE_STAGE_BEGIN                               LoreEventTag = 103
	LoreEventTag_FILE_STAGE_PROGRESS                            LoreEventTag = 104
	LoreEventTag_FILE_STAGE_END                                 LoreEventTag = 105
	LoreEventTag_FILE_STAGE_REVISION                            LoreEventTag = 106
	LoreEventTag_FILE_STAGE_FILE                                LoreEventTag = 107
	LoreEventTag_FILE_UNSTAGE_BEGIN                             LoreEventTag = 108
	LoreEventTag_FILE_UNSTAGE_PROGRESS                          LoreEventTag = 109
	LoreEventTag_FILE_UNSTAGE_END                               LoreEventTag = 110
	LoreEventTag_FILE_UNSTAGE_REVISION                          LoreEventTag = 111
	LoreEventTag_FILE_UNSTAGE_FILE                              LoreEventTag = 112
	LoreEventTag_FRAGMENT_WRITE                                 LoreEventTag = 113
	LoreEventTag_LAYER_ADD                                      LoreEventTag = 114
	LoreEventTag_LAYER_ENTRY                                    LoreEventTag = 115
	LoreEventTag_LAYER_REMOVE                                   LoreEventTag = 116
	LoreEventTag_LAYER_STAGED_ENTRY                             LoreEventTag = 117
	LoreEventTag_LINK_BRANCH_CREATE                             LoreEventTag = 118
	LoreEventTag_LINK_CHANGE                                    LoreEventTag = 119
	LoreEventTag_LINK_ENTRY                                     LoreEventTag = 120
	LoreEventTag_LINK_INFO                                      LoreEventTag = 121
	LoreEventTag_LOCK_FILE_ACQUIRE_BEGIN                        LoreEventTag = 122
	LoreEventTag_LOCK_FILE_ACQUIRE                              LoreEventTag = 123
	LoreEventTag_LOCK_FILE_STATUS_BEGIN                         LoreEventTag = 124
	LoreEventTag_LOCK_FILE_STATUS                               LoreEventTag = 125
	LoreEventTag_LOCK_FILE_QUERY_BEGIN                          LoreEventTag = 126
	LoreEventTag_LOCK_FILE_QUERY                                LoreEventTag = 127
	LoreEventTag_LOCK_FILE_RELEASE_BEGIN                        LoreEventTag = 128
	LoreEventTag_LOCK_FILE_RELEASE                              LoreEventTag = 129
	LoreEventTag_METADATA_CLEAR_FILE                            LoreEventTag = 130
	LoreEventTag_METADATA_CLEAR_REVISION                        LoreEventTag = 131
	LoreEventTag_PATH_IGNORE                                    LoreEventTag = 132
	LoreEventTag_REPOSITORY_CREATE                              LoreEventTag = 133
	LoreEventTag_REPOSITORY_CLONE_BEGIN                         LoreEventTag = 134
	LoreEventTag_REPOSITORY_CLONE_PROGRESS                      LoreEventTag = 135
	LoreEventTag_REPOSITORY_CLONE_END                           LoreEventTag = 136
	LoreEventTag_DEPENDENCY_RESOLVE_BEGIN                       LoreEventTag = 137
	LoreEventTag_DEPENDENCY_RESOLVE_ITEM                        LoreEventTag = 138
	LoreEventTag_DEPENDENCY_RESOLVE_END                         LoreEventTag = 139
	LoreEventTag_REPOSITORY_DATA                                LoreEventTag = 140
	LoreEventTag_REPOSITORY_CONFIG_GET                          LoreEventTag = 141
	LoreEventTag_REPOSITORY_DUMP_BEGIN                          LoreEventTag = 142
	LoreEventTag_REPOSITORY_DUMP_END                            LoreEventTag = 143
	LoreEventTag_REPOSITORY_LIST_ENTRY                          LoreEventTag = 144
	LoreEventTag_REPOSITORY_INSTANCE                            LoreEventTag = 145
	LoreEventTag_REPOSITORY_VERIFY_STATE_BEGIN                  LoreEventTag = 146
	LoreEventTag_REPOSITORY_VERIFY_STATE_END                    LoreEventTag = 147
	LoreEventTag_REPOSITORY_VERIFY_FRAGMENT                     LoreEventTag = 148
	LoreEventTag_REPOSITORY_VERIFY_FRAGMENT_MATCH               LoreEventTag = 149
	LoreEventTag_REPOSITORY_VERIFY_FRAGMENT_REMOTE              LoreEventTag = 150
	LoreEventTag_REPOSITORY_STATE_DUMP                          LoreEventTag = 151
	LoreEventTag_REPOSITORY_STATE_DUMP_NODE                     LoreEventTag = 152
	LoreEventTag_REPOSITORY_STATUS_REVISION                     LoreEventTag = 153
	LoreEventTag_REPOSITORY_STATUS_FILE                         LoreEventTag = 154
	LoreEventTag_REPOSITORY_STATUS_COUNT                        LoreEventTag = 155
	LoreEventTag_REPOSITORY_STATUS_SUMMARY                      LoreEventTag = 156
	LoreEventTag_REPOSITORY_STORE_IMMUTABLE_QUERY               LoreEventTag = 157
	LoreEventTag_REVISION_COMMIT_BEGIN                          LoreEventTag = 158
	LoreEventTag_REVISION_COMMIT_PROGRESS                       LoreEventTag = 159
	LoreEventTag_REVISION_COMMIT_END                            LoreEventTag = 160
	LoreEventTag_REVISION_COMMIT_REVISION                       LoreEventTag = 161
	LoreEventTag_REVISION_INFO                                  LoreEventTag = 162
	LoreEventTag_REVISION_INFO_DELTA                            LoreEventTag = 163
	LoreEventTag_REVISION_DIFF_FILE                             LoreEventTag = 164
	LoreEventTag_REVISION_FIND                                  LoreEventTag = 165
	LoreEventTag_REVISION_HISTORY                               LoreEventTag = 166
	LoreEventTag_REVISION_HISTORY_ENTRY                         LoreEventTag = 167
	LoreEventTag_REVISION_RESTORE_FILE_BEGIN                    LoreEventTag = 168
	LoreEventTag_REVISION_RESTORE_FILE                          LoreEventTag = 169
	LoreEventTag_REVISION_RESTORE_FILE_END                      LoreEventTag = 170
	LoreEventTag_REVISION_RESTORE_FRAGMENT_BEGIN                LoreEventTag = 171
	LoreEventTag_REVISION_RESTORE_FRAGMENT_PROGRESS             LoreEventTag = 172
	LoreEventTag_REVISION_RESTORE_FRAGMENT_END                  LoreEventTag = 173
	LoreEventTag_REVISION_RESTORE_REVISION                      LoreEventTag = 174
	LoreEventTag_REVISION_RESTORE_SYNC_BEGIN                    LoreEventTag = 175
	LoreEventTag_REVISION_RESTORE_SYNC_END                      LoreEventTag = 176
	LoreEventTag_REVISION_RESOLVE                               LoreEventTag = 177
	LoreEventTag_REVISION_SYNC_TARGET                           LoreEventTag = 178
	LoreEventTag_REVISION_SYNC_FILE                             LoreEventTag = 179
	LoreEventTag_REVISION_SYNC_PROGRESS                         LoreEventTag = 180
	LoreEventTag_REVISION_SYNC_REVISION                         LoreEventTag = 181
	LoreEventTag_REVISION_BISECT                                LoreEventTag = 182
	LoreEventTag_NOTIFICATION_BRANCH_CREATED                    LoreEventTag = 183
	LoreEventTag_NOTIFICATION_BRANCH_DELETED                    LoreEventTag = 184
	LoreEventTag_NOTIFICATION_BRANCH_PUSHED                     LoreEventTag = 185
	LoreEventTag_NOTIFICATION_RESOURCE_LOCKED                   LoreEventTag = 186
	LoreEventTag_NOTIFICATION_RESOURCE_UNLOCKED                 LoreEventTag = 187
	LoreEventTag_NOTIFICATION_SUBSCRIBED                        LoreEventTag = 188
	LoreEventTag_NOTIFICATION_UNSUBSCRIBED                      LoreEventTag = 189
	LoreEventTag_SHARED_STORE_CREATE                            LoreEventTag = 190
	LoreEventTag_SHARED_STORE_INFO                              LoreEventTag = 191
	LoreEventTag_SHARED_STORE_LIST                              LoreEventTag = 192
	LoreEventTag_LINK_STAGED_ENTRY                              LoreEventTag = 193
	LoreEventTag_STORAGE_OPENED                                 LoreEventTag = 194
	LoreEventTag_STORAGE_PUT_ITEM_COMPLETE                      LoreEventTag = 195
	LoreEventTag_STORAGE_GET_HEADER                             LoreEventTag = 196
	LoreEventTag_STORAGE_GET_DATA                               LoreEventTag = 197
	LoreEventTag_STORAGE_GET_ITEM_COMPLETE                      LoreEventTag = 198
	LoreEventTag_STORAGE_GET_METADATA_ITEM_COMPLETE             LoreEventTag = 199
	LoreEventTag_STORAGE_COPY_ITEM_COMPLETE                     LoreEventTag = 200
	LoreEventTag_STORAGE_OBLITERATE_ITEM_COMPLETE               LoreEventTag = 201
	LoreEventTag_STORAGE_UPLOAD_ITEM_COMPLETE                   LoreEventTag = 202
	LoreEventTag_REVISION_TREE_LOADED                           LoreEventTag = 203
	LoreEventTag_REVISION_TREE_RESOLVE_PATH_COMPLETE            LoreEventTag = 204
	LoreEventTag_REVISION_TREE_CHILD                            LoreEventTag = 205
	LoreEventTag_REVISION_TREE_NODE_INFO                        LoreEventTag = 206
	LoreEventTag_REVISION_TREE_NODE_PATH                        LoreEventTag = 207
	LoreEventTag_REVISION_TREE_ADD_COMPLETE                     LoreEventTag = 208
	LoreEventTag_REVISION_TREE_DELETE_COMPLETE                  LoreEventTag = 209
	LoreEventTag_REVISION_TREE_MODIFY_COMPLETE                  LoreEventTag = 210
	LoreEventTag_REVISION_TREE_MOVE_COMPLETE                    LoreEventTag = 211
	LoreEventTag_REVISION_TREE_METADATA_SET_COMPLETE            LoreEventTag = 212
	LoreEventTag_REVISION_TREE_METADATA_GET_COMPLETE            LoreEventTag = 213
	LoreEventTag_REVISION_TREE_COMMIT_COMPLETE                  LoreEventTag = 214
	LoreEventTag_REVISION_TREE_CLOSE_COMPLETE                   LoreEventTag = 215
	LoreEventTag_REVISION_TREE_LIST_CHILDREN_BEGIN              LoreEventTag = 216
	LoreEventTag_REVISION_TREE_INFO                             LoreEventTag = 217
	LoreEventTag_STORAGE_MUTABLE_LOAD_ITEM_COMPLETE             LoreEventTag = 218
	LoreEventTag_STORAGE_MUTABLE_STORE_ITEM_COMPLETE            LoreEventTag = 219
	LoreEventTag_STORAGE_MUTABLE_COMPARE_AND_SWAP_ITEM_COMPLETE LoreEventTag = 220
	LoreEventTag_STORAGE_MUTABLE_LIST_ENTRY                     LoreEventTag = 221
	LoreEventTag_STORAGE_MUTABLE_LIST_ITEM_COMPLETE             LoreEventTag = 222
	LoreEventTag_EVICTION_BEGIN                                 LoreEventTag = 223
	LoreEventTag_EVICTION_PROGRESS                              LoreEventTag = 224
	LoreEventTag_EVICTION_END                                   LoreEventTag = 225
	LoreEventTag_COMPACTION_BEGIN                               LoreEventTag = 226
	LoreEventTag_COMPACTION_PROGRESS                            LoreEventTag = 227
	LoreEventTag_COMPACTION_END                                 LoreEventTag = 228
	LoreEventTag_REVISION_TREE_BATCH_COMPLETE                   LoreEventTag = 229
	LoreEventTag_REVISION_TREE_METADATA_CLEAR_COMPLETE          LoreEventTag = 230
	LoreEventTag_REVISION_COMMIT_STATS                          LoreEventTag = 231
	LoreEventTag_BRANCH_PUSH_STATS                              LoreEventTag = 232
	LoreEventTag_SERVICE_STATUS                                 LoreEventTag = 233
	LoreEventTag_SERVICE_MESSAGE                                LoreEventTag = 234
	LoreEventTag_AUTH_PENDING                                   LoreEventTag = 235
	LoreEventTag_STORAGE_GET_FRAGMENT                           LoreEventTag = 236
	LoreEventTag_FILE_AUDIT                                     LoreEventTag = 237
	LoreEventTag_REPOSITORY_INSTANCE_DELETE_BEGIN               LoreEventTag = 238
	LoreEventTag_REPOSITORY_INSTANCE_DELETE_PROGRESS            LoreEventTag = 239
	LoreEventTag_REPOSITORY_INSTANCE_DELETE_COMPLETE            LoreEventTag = 240
	LoreEventTag_REPOSITORY_INSTANCE_MOVE_BEGIN                 LoreEventTag = 241
	LoreEventTag_REPOSITORY_INSTANCE_MOVE_COMPLETE              LoreEventTag = 242
	LoreEventTag_REPOSITORY_INSTANCE_CLONE_BEGIN                LoreEventTag = 243
	LoreEventTag_REPOSITORY_INSTANCE_CLONE_PROGRESS             LoreEventTag = 244
	LoreEventTag_REPOSITORY_INSTANCE_CLONE_COMPLETE             LoreEventTag = 245
	LoreEventTag_REVISION_GRAPH_BRANCH                          LoreEventTag = 246
	LoreEventTag_REVISION_GRAPH_INSTANCE                        LoreEventTag = 247
	LoreEventTag_REVISION_GRAPH_REVISION                        LoreEventTag = 248
	LoreEventTag_REVISION_GRAPH_LOCATION_COMPLETE               LoreEventTag = 249
	LoreEventTag_REVISION_GRAPH_BRANCH_METADATA                 LoreEventTag = 250
	LoreEventTag_REVISION_GRAPH_BRANCH_SYNCED                   LoreEventTag = 251
	LoreEventTag_BRANCH_MERGE_LINK_PIN_CONFLICT                 LoreEventTag = 252
	LoreEventTag_BRANCH_MERGE_LINK_PIN_RESOLVED                 LoreEventTag = 253
	LoreEventTag_STORAGE_PUT_STATS                              LoreEventTag = 254
	LoreEventTag_REVISION_GRAPH_BRANCH_PUSHED                   LoreEventTag = 255
	LoreEventTag_SCOPE_CREATE                                   LoreEventTag = 256
	LoreEventTag_SCOPE_INFO                                     LoreEventTag = 257
	LoreEventTag_SCOPE_RENAME                                   LoreEventTag = 258
	LoreEventTag_SCOPE_ARCHIVE                                  LoreEventTag = 259
	LoreEventTag_BRANCH_SCOPE                                   LoreEventTag = 260
	LoreEventTag_NOTIFICATION_REPOSITORY_RENAMED                LoreEventTag = 261
	LoreEventTag_FILE_UNMERGEABLE                               LoreEventTag = 262
)
