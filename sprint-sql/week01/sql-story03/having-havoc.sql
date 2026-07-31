SELECT department_id, 
COUNT(employee_id) AS employee_count, 
AVG(salary) as average_salary
FROM employees
GROUP BY department_id
HAVING 
COUNT(employee_id) > 2 AND
AVG(salary) < 75000
ORDER BY department_id;