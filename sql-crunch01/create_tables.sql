CREATE TABLE Books (
    book_id INT PRIMARY KEY,
    title VARCHAR(255),
    author_id INT,
    genre_id INT,
    year_published INT
);

CREATE TABLE Patrons (
    patron_id INT PRIMARY KEY,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    email VARCHAR(100),
    phone_number VARCHAR(15)
);

CREATE TABLE Loans (
    loan_id INT PRIMARY KEY,
    book_id INT,
    patron_id INT,
    loan_date DATE,
    return_date DATE
);

CREATE TABLE Authors (
    author_id INT PRIMARY KEY,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    birth_year INT
);

CREATE TABLE Genres (
    genre_id INT PRIMARY KEY,
    name VARCHAR(100),
    description TEXT
);
