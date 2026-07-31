SELECT c.CustomerId, 
       c.FirstName || ' ' || c.LastName AS CustomerName, 
       e.FirstName || ' ' || e.LastName AS SupportRepName,
       e.Title AS SupportRepTitle
FROM customers c
JOIN employees e ON c.SupportRepId = e.EmployeeId
ORDER BY c.FirstName ASC;

SELECT i.InvoiceId, i.InvoiceDate, 
c.FirstName || ' ' || c.LastName  AS CustomerName
FROM invoices i
JOIN customers c ON i.CustomerId = c.CustomerId
ORDER BY CustomerName DESC;

SELECT t.Trackid, 
t.Name AS  TrackName,
a.Title AS AlbumTitle,
ar.Name AS ArtistName
FROM tracks t
JOIN albums a ON t.Albumid = a.Albumid 
JOIN artists ar ON  a.Artistid = ar.Artistid
ORDER BY TrackName DESC;

SELECT i.InvoiceLineid,
t.Name AS TrackName, 
a.Title AS AlbumTitle,
ar.Name AS ArtistName
FROM invoice_items i
JOIN tracks t ON i.Trackid = t.Trackid
JOIN albums a ON t.Albumid = a.Albumid
JOIN artists ar ON a.Artistid = ar.Artistid
ORDER BY AlbumTitle ASC;
