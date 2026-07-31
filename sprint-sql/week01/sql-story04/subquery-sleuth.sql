SELECT a.first_name, a.last_name
FROM employees a
JOIN departments b
ON a.department_id = b.department_id
WHERE b.budget = (
    SELECT MAX(budget)
    FROM departments
);