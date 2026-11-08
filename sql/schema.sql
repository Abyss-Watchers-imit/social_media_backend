CREATE TABLE IF NOT EXISTS posts (
    postid SERIAL PRIMARY KEY,
    author VARCHAR(50) NOT NULL,
    content TEXT,
    likes INT
);