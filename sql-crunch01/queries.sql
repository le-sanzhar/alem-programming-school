#1 task
SELECT * FROM Books;
SELECT title, year_published FROM Books;

#2 task
INSERT INTO Patrons (patron_id, first_name, last_name, email, phone_number) VALUES
(11, 'Dias', 'Myssyr', 'dias.myssyr@nu.edu.kz', '+7-705-489-65-55');

#3 task
SELECT
first_name || ' ' || last_name AS full_name
FROM Patrons;

SELECT
title,
(strftime('%Y', 'now') - year_published) AS book_age
FROM Books;

#4 task
SELECT * FROM Books
WHERE year_published > 2000;

SELECT * FROM Patrons
WHERE last_name LIKE ('%Smith');


#5 task
select title from Books
where SUBSTR(title, 1, 3) = 'The'
order by year_published DESC;

#6 task
--Text Operations
SELECT 
upper(email)
FROM Patrons;

SELECT
first_name, last_name
FROM Patrons
WHERE first_name LIKE '%a';

#7 task
--Unique Values:
SELECT DISTINCT g.name FROM Genres g
JOIN Books b ON b.genre_id = g.genre_id;

#8 task

select count(book_id), min(year_published) from books;

#9 task
SELECT 
a.first_name || ' ' || a.last_name AS full_name,
COUNT(b.book_id) AS books_count
FROM 
Authors a
LEFT JOIN  Books b ON a.author_id = b.author_id
GROUP BY a.author_id;

SELECT 
ROUND(AVG(book_count), 2) 
FROM (
    SELECT 
    p.patron_id, 
    COUNT(l.book_id) AS book_count
    FROM Patrons p
    LEFT JOIN Loans l ON p.patron_id = l.patron_id
    GROUP BY 
    p.patron_id
);

#10 task
--Filtering Groups: 
--List authors who have written more than 2 books.
--Find patrons who have borrowed more than 3 books.

SELECT first_name, last_name 
FROM Authors 
WHERE author_id IN (
    SELECT author_id 
    FROM Books
    GROUP BY author_id
    HAVING COUNT(author_id) > 2
);

SELECT first_name, last_name
FROM Patrons
WHERE patron_id IN (
    SELECT patron_id
    FROM Loans
    GROUP BY patron_id
    HAVING COUNT(patron_id) > 3
);


#11 task
select b.title, b.book_id, count(l.loan_id) as loan_count 
from  Books b
join Loans l on b.book_id = l.book_id
group by b. title
having count(l.loan_id) = (
    select max(loan_count)
    from(
        select count(l.loan_id) as loan_count
        from Loans l
        group by l.book_id
    )
);

#12 task
SELECT
p.first_name || ' ' || p.last_name AS full_name
FROM Patrons p
WHERE NOT EXISTS (
    SELECT b.book_id
    FROM Books b
    JOIN Genres g ON b.genre_id = g.genre_id
    WHERE g.name = 'Science Fiction'
    AND b.book_id NOT IN(
        SELECT l.book_id
        FROM Loans l
        WHERE l.patron_id = p.patron_id
    )
);

#13 task
--Nested Aggregates: 
--For each author, display their name and the average age of their books.
SELECT a.first_name, a.last_name, ROUND(AVG(b.year_published),2) AS average_age
FROM Authors a
JOIN Books b ON a.author_id = b.author_id
GROUP BY a.author_id;


#14 task
select b.title from Books b 
left join Loans l on b.book_id = l.book_id
where b.year_published < (
    select AVG(year_published) from Books
)
group by b.book_id, b.title
having count(l.loan_id) = 0;


#15 task
SELECT
p.first_name || ' ' || p.last_name AS full_name, COUNT(l.book_id) as total_number_of_books
FROM Patrons p 
JOIN Loans l ON p.patron_id = l.patron_id
JOIN Books b ON l.book_id = b.book_id
WHERE b.year_published > 2010
GROUP by p.patron_id;

#16 task
--Subqueries in SELECT Clause:
--List all books along with the number of times each has been borrowed.

SELECT 
    b.title,
    (SELECT COUNT(*) 
     FROM Loans l 
     WHERE l.book_id = b.book_id) AS borrow_count
FROM Books b
ORDER BY borrow_count DESC;

#17 task
select a.first_name || ' ' || a.last_name as full_name from Authors a
join Books b on b.author_id = a.author_id
where a.last_name LIKE '%son'
group by a.first_name
having b.title LIKE '%Data%';

#18 task
SELECT 
    l.loan_id,
    p.first_name || ' ' || p.last_name AS patron_name,
    b.title AS book_title,
    l.loan_date,
    l.return_date,
    DATE('now') AS current_date,
    julianday(DATE('now')) - julianday(l.loan_date) AS days_overdue
FROM Loans l
JOIN Patrons p ON l.patron_id = p.patron_id
JOIN Books b ON l.book_id = b.book_id
WHERE l.return_date IS NULL 
AND julianday(DATE('now')) - julianday(l.loan_date) > 30;

#19 task
--Combined Aggregate Functions:
--Find the genre with the highest average book age.

SELECT g.name AS genre, 
       AVG(strftime('%Y', 'now') - b.year_published) AS average_book_age
FROM Books b
JOIN Genres g ON b.genre_id = g.genre_id
GROUP BY g.name
ORDER BY average_book_age DESC
LIMIT 1;


#20 task
SELECT p.first_name, p.last_name
FROM Patrons p
JOIN Loans l ON p.patron_id = l.patron_id
GROUP BY p.patron_id, p.first_name, p.last_name
HAVING COUNT(l.loan_id) > (
    SELECT AVG(patron_book_count)
    FROM (
        SELECT COUNT(l2.loan_id) AS patron_book_count
        FROM Loans l2
        GROUP BY l2.patron_id
    ) AS average_borrow_count
);

#1 bonus task (Correlated Subqueries):
SELECT 
    p.first_name || ' ' || p.last_name AS full_name
FROM Patrons p
WHERE NOT EXISTS (
SELECT b.book_id
FROM Books b
WHERE b.author_id = (SELECT a.author_id FROM Authors a WHERE a.last_name = 'Orwell') 
    AND b.book_id NOT IN (
    SELECT l.book_id
    FROM Loans l
    WHERE l.patron_id = p.patron_id
    )
);