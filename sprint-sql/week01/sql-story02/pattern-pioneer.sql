SELECT  first_name, last_name, position, email
FROM employees
WHERE first_name LIKE 'M%';

SELECT  first_name, last_name, position, email
FROM employees
WHERE last_name LIKE '%son';

SELECT  first_name, last_name, position, email
FROM employees 
WHERE email LIKE '%.w%';

SELECT first_name, last_name, position, email
FROM employees
WHERE position LIKE 'Senior%'