SELECT e.FirstName || ' ' || e.LastName AS EmployeeName,
c.FirstName || ' ' || c.LastName AS CustomerName,
i.InvoiceId, i.InvoiceDate,
t.Name AS TrackName,
a.Title AS AlbumTitle,
ar.Name AS ArtistName,
g.Name AS GenreName,
m.Name AS MediaTypeName
FROM invoices i
JOIN customers c ON i.CustomerId = c.CustomerId
JOIN employees e ON c.SupportRepId = e.EmployeeId
JOIN invoice_items ii ON i.InvoiceId = ii.InvoiceId
JOIN tracks t ON ii.TrackId = t.TrackId
JOIN albums a ON t.AlbumId = a.AlbumId
JOIN artists ar ON a.Artistid = ar.Artistid
JOIN genres g ON t.GenreId = g.GenreId
JOIN media_types m ON t.MediaTypeId = m.MediaTypeId
ORDER BY e.FirstName, e.LastName, c.FirstName, c.LastName, i.InvoiceDate;


