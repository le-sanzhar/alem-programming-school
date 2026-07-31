SELECT department_id, AVG(salary) AS average_salary
FROM employees

WHERE hire_date > '2015-01-01'
GROUP BY department_id
HAVING AVG(salary) > 70000
ORDER BY department_id;