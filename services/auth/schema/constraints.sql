ALTER TABLE "workspace_members" ADD CONSTRAINT "fk_workspace_members_workspace_id" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_members" ADD CONSTRAINT "fk_workspace_members_user_id" FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_workspace_id" FOREIGN KEY ("workspace_id") REFERENCES "workspaces" ("id") ON DELETE CASCADE;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_invited_by" FOREIGN KEY ("invited_by") REFERENCES "users" ("id") ON DELETE RESTRICT;
ALTER TABLE "workspace_invitations" ADD CONSTRAINT "fk_workspace_invitations_accepted_user_id" FOREIGN KEY ("accepted_user_id") REFERENCES "users" ("id") ON DELETE SET NULL;
CREATE UNIQUE INDEX "uniq_workspace_invitations_pending" ON "workspace_invitations" ("workspace_id", LOWER("email")) WHERE status = 'pending' AND deleted_at IS NULL;
