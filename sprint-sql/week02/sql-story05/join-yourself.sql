SELECT 
e.FirstName AS ManagerFirstName,
e.LastName AS ManagerLastName,
e.Title AS ManagerTitle,
COUNT(a.EmployeeId) AS SubordinateCount
FROM employees e
LEFT JOIN employees a ON e.EmployeeId = a.ReportsTo
GROUP BY e.EmployeeId
HAVING COUNT(a.EmployeeId) > 0
ORDER BY e.LastName ASC, e.FirstName ASC;
