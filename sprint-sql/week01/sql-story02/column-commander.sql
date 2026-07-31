SELECT first_name, last_name
FROM employees
WHERE department_id = 1;
SELECT email AS contact_info, position AS job_title
FROM employees
WHERE position = 'Lead Engsdineer';
SELECT first_name AS given_name, last_name, salary AS monthly_income
FROM employees;