SELECT a.first_name, a.last_name, a.salary, a.department_id
FROM employees a
ORDER BY a.department_id ASC, a.salary DESC, a.last_name ASC;

SELECT b.name, b.budget, COUNT(a.employee_id) AS number_of_employees
FROM departments b
LEFT JOIN employees a ON b.department_id = a.department_id
GROUP BY b.department_id
ORDER BY number_of_employees DESC, b.name ASC;

SELECT a.name, a.price, a.rating, a.quantity
FROM products a
ORDER BY a.rating DESC, a.price ASC, a.quantity DESC;

SELECT a.first_name, a.last_name, a.hire_date, CAST((JULIANDAY('now') - JULIANDAY(a.hire_date)) / 365.25 AS INTEGER) AS years_of_service
FROM employees a
WHERE a.hire_date >= DATE('now', '-5 years')
ORDER BY years_of_service DESC, a.hire_date ASC;
