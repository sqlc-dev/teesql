CREATE TABLE logs (id INT, message NVARCHAR(200), type INT, query NVARCHAR(MAX));
SELECT message, type, query FROM logs;
SELECT l.message, l.type FROM logs AS l WHERE message = N'x' ORDER BY type;
INSERT INTO logs (message, type) VALUES (N'x', 1);
INSERT INTO logging.entries (message) VALUES (@message);
UPDATE logs SET message = N'y', type = 2 WHERE query IS NULL;
SELECT status, level, name, role, state, value, password, login, language, job, stats FROM t;
