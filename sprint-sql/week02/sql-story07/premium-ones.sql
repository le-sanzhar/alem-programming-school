SELECT t.Name, (t.Milliseconds/1000) AS Seconds, t.UnitPrice, g.Name, (SELECT COUNT(InvoiceId) FROM invoice_items
GROUP BY TrackId
HAVING invoice_items.TrackId = t.TrackId) AS PurchaseCount
FROM tracks t
INNER JOIN genres g USING(GenreId)
WHERE Seconds > 300 
AND PurchaseCount >= 2 
AND NOT g.name = 'Heavy Metal'
AND t.UnitPrice > (SELECT AVG(UnitPrice) FROM tracks
GROUP BY GenreId
HAVING tracks.GenreId = t.GenreId)
ORDER BY PurchaseCount DESC, t.UnitPrice DESC;