-- Knova Phase 1 Initial PostgreSQL Schema (13 Core Tables)
-- Logical Source of Truth for Workspace, Asset Version Kernel, Agent Runtime, and Materialization Dispatch.
-- Physical search indexes (source vs derived channels) store only current published materialized projections.

BEGIN;

-- ============================================================================
-- 1. workspaces: Domain-goal bounded knowledge compilation workspaces
--    (No workspace-level version; point-in-time view is derived from published_at)
-- ============================================================================
CREATE TABLE workspaces (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    domain_goal     TEXT NOT NULL,
    boundary_json   JSONB NOT NULL DEFAULT '{}'::jsonb,
    impact_policy   TEXT NOT NULL DEFAULT 'mark_stale'
                    CHECK (impact_policy IN ('auto_draft', 'mark_stale', 'human_review')),
    policy_json     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================================
-- 2. sample_questions: Representative user questions driving scenario profiling
--    (Reserved columns for Phase 2 Eval promotion)
-- ============================================================================
CREATE TABLE sample_questions (
    id                TEXT PRIMARY KEY,
    workspace_id      TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    question_text     TEXT NOT NULL,
    expected_focus    TEXT NOT NULL DEFAULT '',
    tags_json         JSONB NOT NULL DEFAULT '[]'::jsonb,
    promoted_to_eval  BOOLEAN NOT NULL DEFAULT FALSE,
    eval_case_id      TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_sample_questions_workspace ON sample_questions(workspace_id);

-- ============================================================================
-- 3. scenario_profiles: Compiled profile guiding which forms and rules apply
-- ============================================================================
CREATE TABLE scenario_profiles (
    id              TEXT PRIMARY KEY,
    workspace_id    TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    profile_version INTEGER NOT NULL CHECK (profile_version > 0),
    enabled_forms   JSONB NOT NULL DEFAULT '[]'::jsonb,
    profile_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (workspace_id, profile_version)
);
CREATE INDEX idx_scenario_profiles_active ON scenario_profiles(workspace_id, is_active);

-- ============================================================================
-- 4. artifacts: Managed knowledge artifacts inside a workspace
-- ============================================================================
CREATE TABLE artifacts (
    id                  TEXT PRIMARY KEY,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    form_type           TEXT NOT NULL,
    title               TEXT NOT NULL,
    confirm_mode        TEXT NOT NULL DEFAULT 'manual'
                        CHECK (confirm_mode IN ('auto', 'manual', 'locked')),
    index_channel       TEXT NOT NULL
                        CHECK (index_channel IN ('source', 'derived')),
    current_version_id  TEXT,
    stale               BOOLEAN NOT NULL DEFAULT FALSE,
    metadata_json       JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_artifacts_workspace_form ON artifacts(workspace_id, form_type);

-- ============================================================================
-- 5. item_revisions: Immutable content-addressed items (SHA-256 normalized hash)
-- ============================================================================
CREATE TABLE item_revisions (
    normalized_hash TEXT PRIMARY KEY,
    form_type       TEXT NOT NULL,
    item_key        TEXT NOT NULL,
    canonical_json  JSONB NOT NULL,
    raw_object_uri  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_item_revisions_form_key ON item_revisions(form_type, item_key);

-- ============================================================================
-- 6. changesets: Atomic multi-artifact publish / rollback unit
-- ============================================================================
CREATE TABLE changesets (
    id                      TEXT PRIMARY KEY,
    workspace_id            TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    session_id              TEXT,
    actor_type              TEXT NOT NULL CHECK (actor_type IN ('human', 'agent', 'system')),
    actor_id                TEXT NOT NULL,
    status                  TEXT NOT NULL CHECK (status IN ('open', 'committed', 'aborted', 'rolled_back')),
    summary                 TEXT NOT NULL DEFAULT '',
    rollback_of_changeset   TEXT REFERENCES changesets(id),
    committed_at            TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_changesets_workspace_status ON changesets(workspace_id, status);

-- ============================================================================
-- 7. artifact_versions: Formal immutable versions with layered Manifest snapshot
-- ============================================================================
CREATE TABLE artifact_versions (
    id                  TEXT PRIMARY KEY,
    artifact_id         TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    version_number      INTEGER NOT NULL CHECK (version_number > 0),
    changeset_id        TEXT NOT NULL REFERENCES changesets(id),
    parent_version_id   TEXT REFERENCES artifact_versions(id),
    manifest_hash       TEXT NOT NULL,
    manifest_layers     JSONB NOT NULL,
    status              TEXT NOT NULL DEFAULT 'published'
                        CHECK (status IN ('published', 'retracted')),
    retracted_reason    TEXT,
    retracted_at        TIMESTAMPTZ,
    published_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (artifact_id, version_number)
);
CREATE INDEX idx_artifact_versions_pit ON artifact_versions(workspace_id, artifact_id, published_at DESC);
CREATE INDEX idx_artifact_versions_retracted ON artifact_versions(artifact_id, manifest_hash) WHERE status = 'retracted';

ALTER TABLE artifacts
    ADD CONSTRAINT fk_artifacts_current_version
    FOREIGN KEY (current_version_id) REFERENCES artifact_versions(id);

-- ============================================================================
-- 8. drafts: Session edit overlay with BaseVersionID optimistic concurrency check
-- ============================================================================
CREATE TABLE drafts (
    id                  TEXT PRIMARY KEY,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    artifact_id         TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    session_id          TEXT NOT NULL,
    changeset_id        TEXT REFERENCES changesets(id),
    base_version_id     TEXT REFERENCES artifact_versions(id),
    manifest_hash       TEXT NOT NULL,
    manifest_layers     JSONB NOT NULL,
    status              TEXT NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active', 'published', 'discarded')),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_drafts_artifact_session ON drafts(artifact_id, session_id, status);

-- ============================================================================
-- 9. lineage_edges: Fixed ItemRevision references for reverse impact analysis
-- ============================================================================
CREATE TABLE lineage_edges (
    id                  TEXT PRIMARY KEY,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    source_artifact_id  TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    source_item_hash    TEXT NOT NULL REFERENCES item_revisions(normalized_hash),
    target_artifact_id  TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    target_item_hash    TEXT NOT NULL REFERENCES item_revisions(normalized_hash),
    relation_type       TEXT NOT NULL DEFAULT 'derived_from',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (source_item_hash, target_artifact_id, target_item_hash, relation_type)
);
CREATE INDEX idx_lineage_reverse_artifact ON lineage_edges(workspace_id, source_artifact_id);
CREATE INDEX idx_lineage_reverse_item ON lineage_edges(workspace_id, source_item_hash);

-- ============================================================================
-- 10. intent_constraints: Versioned control assets capturing human edit rationales
-- ============================================================================
CREATE TABLE intent_constraints (
    id                  TEXT PRIMARY KEY,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    artifact_id         TEXT REFERENCES artifacts(id) ON DELETE CASCADE,
    constraint_key      TEXT NOT NULL,
    version_number      INTEGER NOT NULL CHECK (version_number > 0),
    rationale           TEXT NOT NULL,
    rule_expression     TEXT NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_by          TEXT NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (workspace_id, constraint_key, version_number)
);
CREATE INDEX idx_intent_constraints_active ON intent_constraints(workspace_id, artifact_id, is_active);

-- ============================================================================
-- 11. agent_sessions: Execution sessions for planner, compiler, and editor agents
-- ============================================================================
CREATE TABLE agent_sessions (
    id              TEXT PRIMARY KEY,
    workspace_id    TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    agent_role      TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('running', 'waiting_human', 'completed', 'failed', 'cancelled')),
    dag_state_json  JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_agent_sessions_workspace ON agent_sessions(workspace_id, status);

-- ============================================================================
-- 12. agent_events: Append-only event log for tool calls, LLM turns, and audits
-- ============================================================================
CREATE TABLE agent_events (
    id              BIGSERIAL PRIMARY KEY,
    session_id      TEXT NOT NULL REFERENCES agent_sessions(id) ON DELETE CASCADE,
    seq_no          INTEGER NOT NULL CHECK (seq_no > 0),
    event_type      TEXT NOT NULL,
    payload_json    JSONB NOT NULL DEFAULT '{}'::jsonb,
    trace_id        TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (session_id, seq_no)
);
CREATE INDEX idx_agent_events_session_seq ON agent_events(session_id, seq_no);

-- ============================================================================
-- 13. materialization_jobs: Async physical index sync tasks (dual-channel isolated)
-- ============================================================================
CREATE TABLE materialization_jobs (
    id                  TEXT PRIMARY KEY,
    workspace_id        TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    changeset_id        TEXT NOT NULL REFERENCES changesets(id),
    artifact_id         TEXT NOT NULL REFERENCES artifacts(id) ON DELETE CASCADE,
    artifact_version_id TEXT NOT NULL REFERENCES artifact_versions(id),
    index_channel       TEXT NOT NULL CHECK (index_channel IN ('source', 'derived')),
    status              TEXT NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'dead_letter')),
    attempt_count       INTEGER NOT NULL DEFAULT 0,
    last_error          TEXT,
    scheduled_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at        TIMESTAMPTZ
);
CREATE INDEX idx_materialization_jobs_pending ON materialization_jobs(status, scheduled_at);
CREATE INDEX idx_materialization_jobs_channel ON materialization_jobs(workspace_id, index_channel, status);

COMMIT;
