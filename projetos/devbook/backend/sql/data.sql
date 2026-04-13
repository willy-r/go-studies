SET NAMES utf8mb4;

USE devbook;

INSERT INTO users (name, nick, email, hashed_password)
VALUES
("Usuário 1", "usuario_1", "usuario1@email.com", "$2a$10$ZXLYCwnC.6eIqHLWblCmjeC51bC/xkKRykX179dZsP4wSqSBmbkde"),  -- senha 12345678
("Usuário 2", "usuario_2", "usuario2@email.com", "$2a$10$ZXLYCwnC.6eIqHLWblCmjeC51bC/xkKRykX179dZsP4wSqSBmbkde"),  -- senha 12345678
("Usuário 3", "usuario_3", "usuario3@email.com", "$2a$10$ZXLYCwnC.6eIqHLWblCmjeC51bC/xkKRykX179dZsP4wSqSBmbkde");  -- senha 12345678

INSERT INTO followers (user_id, follower_id)
VALUES
(1, 2),
(3, 1),
(1, 3);

INSERT INTO posts (title, content, author_id)
VALUES
("Publicação do Usuário 1", "Conteúdo da publicação do usuário 1", 1),
("Publicação do Usuário 2", "Conteúdo da publicação do usuário 2", 2),
("Publicação do Usuário 3", "Conteúdo da publicação do usuário 3", 3);
