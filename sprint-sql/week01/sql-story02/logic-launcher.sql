
SELECT a.first_name, a.last_name, a.position, a.salary, a.department_id
FROM employees a
JOIN departments b ON a.department_id = b.department_id
WHERE a.position LIKE '%Engineer%' 
  AND a.salary > 5000;


SELECT a.first_name, a.last_name, a.position, a.salary, a.department_id
FROM employees a
JOIN departments b ON a.department_id = b.department_id
WHERE b.name LIKE 'Engineering' 
   OR b.name LIKE 'Development';


SELECT a.first_name, a.last_name, a.position, a.salary, a.department_id
FROM employees a
JOIN departments b ON a.department_id = b.department_id
WHERE b.name LIKE 'Analytics'
  AND a.salary > 5000;

SELECT a.first_name, a.last_name, a.position, a.salary, a.department_id
FROM employees a
JOIN departments b ON a.department_id = b.department_id
WHERE strftime('%Y', a.hire_date) = '2023'
  AND a.salary < 5000;
