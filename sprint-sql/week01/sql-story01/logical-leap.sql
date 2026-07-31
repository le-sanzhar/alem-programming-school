SELECT first_name, last_name, email
FROM students
WHERE test_score > '85' AND enrollment_date > '1900-01-01' AND enrollment_date < '2023-10-01';