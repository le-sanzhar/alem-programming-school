SELECT department_id, AVG(salary) AS average_salary, MAX(salary) AS max_salary
FROM employees
WHERE position LIKE '%Engineer%'
GROUP BY department_id
HAVING AVG(salary) > 40000 AND
MAX(salary) < 120000
ORDER BY max_salary DESC;