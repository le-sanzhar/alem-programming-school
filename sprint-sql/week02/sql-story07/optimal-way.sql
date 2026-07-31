SELECT 
   c.FirstName || ' ' || c.LastName AS CustomerName,
   COUNT(DISTINCT i.InvoiceId) AS PurchaseCount,
   ROUND(SUM(i.Total), 2) AS TotalSpent,
   ROUND(AVG(i.Total), 2) AS AveragePerPurchase,
   strftime('%Y-%m-%d', MAX(i.InvoiceDate)) AS LastPurchaseDate,
   strftime('%Y-%m-%d', MIN(i.InvoiceDate)) AS FirstPurchaseDate,
   COUNT(DISTINCT it.TrackId) AS UniqueTrackCount,
   ROUND(MAX(i.Total), 2) AS LargestPurchase
FROM customers c
JOIN invoices i ON c.CustomerId = i.CustomerId
JOIN invoice_items it ON i.InvoiceId = it.InvoiceId
GROUP BY c.CustomerId
HAVING COUNT(DISTINCT i.InvoiceId) >= 2
ORDER BY TotalSpent DESC;