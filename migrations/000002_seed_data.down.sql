-- 1. Delete the specific Tasks first (they depend on project and user)
DELETE FROM tasks
WHERE id IN (
             'a1a1a1a1-a1a1-a1a1-a1a1-a1a1a1a1a1a1',
             'b2b2b2b2-b2b2-b2b2-b2b2-b2b2b2b2b2b2',
             'c3c3c3c3-c3c3-c3c3-c3c3-c3c3c3c3c3c3'
    );

-- 2. Delete the specific Project (depends on the owner)
DELETE FROM projects
WHERE id = '18600adb-d87e-4474-aef4-3b649cb34d24';

-- 3. Delete the specific User
DELETE FROM users
WHERE id = '83d4327b-20f7-433d-be33-8360f20c025d';