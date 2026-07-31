SELECT 
first_name,
last_name,
position
FROM employees
WHERE salary > 55000;


SELECT 
first_name,
last_name,
position
FROM employees
WHERE hire_date > '2022-06-01';


SELECT 
first_name,
last_name,
position
FROM employees
WHERE department_id = 2 AND salary < 50000;


SELECT 
first_name,
last_name,
position
FROM employees
WHERE position LIKE '%Lead%';

