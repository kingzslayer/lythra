-- Create "users" table
CREATE TABLE "users" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "email" text NOT NULL,
  "name" text NOT NULL DEFAULT '',
  "status" text NOT NULL DEFAULT 'active',
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_users_status" CHECK (status = ANY (ARRAY['active'::text, 'suspended'::text, 'disabled'::text]))
);
CREATE INDEX "idx_users_deleted_at" ON "users" ("deleted_at");
CREATE UNIQUE INDEX "idx_users_email" ON "users" ("email");

-- Create "workspaces" table
CREATE TABLE "workspaces" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "name" text NOT NULL,
  "status" text NOT NULL DEFAULT 'active',
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_workspaces_status" CHECK (status = ANY (ARRAY['active'::text, 'suspended'::text, 'archived'::text]))
);
CREATE INDEX "idx_workspaces_deleted_at" ON "workspaces" ("deleted_at");

-- Create "workspace_members" table
CREATE TABLE "workspace_members" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "workspace_id" uuid NOT NULL,
  "user_id" uuid NOT NULL,
  "role" text NOT NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  "created_by" uuid NULL,
  "updated_by" uuid NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_workspace_members_role" CHECK (role = ANY (ARRAY['owner'::text, 'admin'::text, 'member'::text]))
);
CREATE INDEX "idx_workspace_members_deleted_at" ON "workspace_members" ("deleted_at");
CREATE INDEX "idx_workspace_members_user_id" ON "workspace_members" ("user_id");
CREATE INDEX "idx_workspace_members_workspace_id_role" ON "workspace_members" ("workspace_id", "role");
CREATE UNIQUE INDEX "uniq_workspace_members_active" ON "workspace_members" ("workspace_id", "user_id") WHERE (deleted_at IS NULL);

-- Create "workspace_invitations" table
CREATE TABLE "workspace_invitations" (
  "id" uuid NOT NULL DEFAULT gen_random_uuid(),
  "workspace_id" uuid NOT NULL,
  "email" text NOT NULL,
  "role" text NOT NULL,
  "token_hash" text NOT NULL,
  "status" text NOT NULL DEFAULT 'pending',
  "invited_by" uuid NOT NULL,
  "expires_at" timestamptz NOT NULL,
  "accepted_user_id" uuid NULL,
  "accepted_at" timestamptz NULL,
  "rejected_at" timestamptz NULL,
  "revoked_at" timestamptz NULL,
  "created_at" timestamptz NOT NULL,
  "updated_at" timestamptz NOT NULL,
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "chk_workspace_invitations_role" CHECK (role = ANY (ARRAY['owner'::text, 'admin'::text, 'member'::text])),
  CONSTRAINT "chk_workspace_invitations_status" CHECK (status = ANY (ARRAY['pending'::text, 'accepted'::text, 'rejected'::text, 'revoked'::text, 'expired'::text]))
);
CREATE INDEX "idx_workspace_invitations_deleted_at" ON "workspace_invitations" ("deleted_at");
CREATE INDEX "idx_workspace_invitations_email_status" ON "workspace_invitations" ("email", "status");
CREATE UNIQUE INDEX "idx_workspace_invitations_token_hash" ON "workspace_invitations" ("token_hash");
CREATE INDEX "idx_workspace_invitations_workspace_id" ON "workspace_invitations" ("workspace_id");
CREATE UNIQUE INDEX "uniq_workspace_invitations_pending" ON "workspace_invitations" ("workspace_id", LOWER("email")) WHERE status = 'pending' AND deleted_at IS NULL;

-- Foreign keys
ALTER TABLE "workspace_members" ADD CONSTRAINT "fk_workspace_members_workspace_id" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_members" ADD CONSTRAINT "fk_workspace_members_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_workspace_id" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_invited_by" FOREIGN KEY ("invited_by") REFERENCES "users" ("id") ON DELETE RESTRICT;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_accepted_user_id" FOREIGN KEY ("accepted_user_id") REFERENCES "users" ("id") ON DELETE SET NULL;
