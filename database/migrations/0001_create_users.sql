-- create_users: applied once by orbel migrate, in a transaction.
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(80) NOT NULL
);
