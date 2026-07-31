SELECT a.first_name, a.last_name, a.department_id,  a.salary, b.name AS department_name
FROM employees a
JOIN departments b ON a.department_id = b.department_id
WHERE a.salary > (
    SELECT AVG(salary)
    FROM employees
    WHERE department_id = a.department_id
) 
AND b.budget > (
    SELECT AVG(budget)
    FROM departments
)
AND a.salary > (
    SELECT AVG(salary)
    FROM employees
)
ORDER BY a.salary DESC;
