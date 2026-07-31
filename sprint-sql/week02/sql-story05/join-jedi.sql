SELECT c.FirstName, c.LastName, i.InvoiceId
FROM customers c
JOIN invoices i ON i.CustomerId = c.CustomerId
ORDER BY c.FirstName ASC;