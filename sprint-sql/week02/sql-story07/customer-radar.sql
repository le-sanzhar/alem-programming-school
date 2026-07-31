SELECT 
c.FirstName,
c.LastName,
COUNT(DISTINCT t.AlbumId) as AlbumsCount,
COUNT(DISTINCT ii.TrackId) as TracksCount,
SUM(i.Total) as TotalSpent
FROM customers c
JOIN invoices i ON c.CustomerId = i.CustomerId
JOIN invoice_items ii ON i.InvoiceId = ii.InvoiceId
JOIN tracks t ON ii.TrackId = t.TrackId
GROUP BY c.CustomerId, c.FirstName, c.LastName
HAVING COUNT(DISTINCT t.AlbumId) >= 3
ORDER BY TotalSpent DESC;