package database

const migrations = `
CREATE TABLE IF NOT EXISTS settings (
  	id 			INTEGER PRIMARY KEY CHECK (id = 1),
  	salt 		BLOB 	NOT NULL,
  	nonce 		BLOB 	NOT NULL,
  	ciphertext 	BLOB 	NOT NULL
);

CREATE TABLE IF NOT EXISTS secrets (
    id 			INTEGER 	PRIMARY KEY,
    name 		TEXT 		NOT NULL 	UNIQUE,
	secrets 	BLOB 		NOT NULL,
	notes 		TEXT, 
    created_at 	TIMESTAMP 	NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at 	TIMESTAMP 	NOT NULL DEFAULT CURRENT_TIMESTAMP
)`

const getSettings = `
SELECT salt, 
       nonce,
       ciphertext 
FROM settings`

const setSettings = `
INSERT INTO settings(id, salt, nonce, ciphertext)
VALUES (1, ?, ?, ?)`

const getSecret = `
SELECT id,
       name,
       secrets,
       notes,
       created_at,
       updated_at 
FROM secrets 
WHERE name = ?`

const setSecret = `
INSERT INTO secrets(name, secrets, notes)
VALUES (?, ?, ?)`
