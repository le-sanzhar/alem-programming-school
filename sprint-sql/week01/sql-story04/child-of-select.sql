SELECT a.first_name, a.last_name, 
(SELECT AVG(salary)
FROM employees
WHERE department_id = a.department_id) 
AS department_avg_salary
FROM employees a
