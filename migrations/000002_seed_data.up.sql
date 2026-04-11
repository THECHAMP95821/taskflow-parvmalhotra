-- 1. Create Test User (Password: password123)
INSERT INTO users (id, name, email, password)
VALUES ('83d4327b-20f7-433d-be33-8360f20c025d', 'Parv Malhotra', 'parv@test.com', '$2a$14$Iec9H6XradLy2O0wifT1vOW.kOmQB6nds6vaUTyaBLj.mQDrxVJvm')
    ON CONFLICT DO NOTHING;

-- 2. Create Test Project
INSERT INTO projects (id, name, description, owner_id)
VALUES ('18600adb-d87e-4474-aef4-3b649cb34d24', 'NovaDB 2.0', 'LSM-Tree based KV store', '83d4327b-20f7-433d-be33-8360f20c025d')
    ON CONFLICT DO NOTHING;

-- 3. Create 3 Tasks
INSERT INTO tasks (id, title, description, status, priority, project_id, creator_id)
VALUES
    ('a1a1a1a1-a1a1-a1a1-a1a1-a1a1a1a1a1a1', 'Design LSM-Tree', 'Define Memtable structures', 'todo', 'high', '18600adb-d87e-4474-aef4-3b649cb34d24', '83d4327b-20f7-433d-be33-8360f20c025d'),
    ('b2b2b2b2-b2b2-b2b2-b2b2-b2b2b2b2b2b2', 'Implement WAL', 'Write-Ahead Log recovery', 'in_progress', 'medium', '18600adb-d87e-4474-aef4-3b649cb34d24', '83d4327b-20f7-433d-be33-8360f20c025d'),
    ('c3c3c3c3-c3c3-c3c3-c3c3-c3c3c3c3c3c3', 'Initial Setup', 'Repo initialization', 'done', 'low', '18600adb-d87e-4474-aef4-3b649cb34d24', '83d4327b-20f7-433d-be33-8360f20c025d')
    ON CONFLICT DO NOTHING;