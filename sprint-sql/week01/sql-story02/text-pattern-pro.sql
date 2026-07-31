SELECT 
CASE 
WHEN budget > 1000000 THEN UPPER(name) || ' - LARGE BUDGET'
WHEN budget BETWEEN 500000 AND 1000000 THEN UPPER(SUBSTR(name, 1, 1)) || LOWER(SUBSTR(name, 2)) || ' - Medium Budget'
ELSE LOWER(name) || ' - small budget'
END AS department_display
FROM departments;

SELECT 
UPPER(last_name) || ', ' || first_name || ' - ' || position || ' in ' || d.name AS employee_info
FROM employees e
JOIN departments d ON e.department_id = d.department_id
WHERE 
(SUBSTR(first_name, 2, 1) IN ('a', 'e')) 
AND (position LIKE '%Manager' OR position LIKE '%Director');

SELECT 
'Product: ' || name || ' | Price: ' || price || ' | Rating: ' || rating AS product_summary
FROM products
WHERE 
    LENGTH(name) - LENGTH(REPLACE(name, ' ', '')) = 1 
    AND rating > (SELECT AVG(rating) FROM products);
