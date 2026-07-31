SELECT t.Name AS TrackName,
a.Title AS AlbumTitle,
ar.Name AS ArtistName,
g.Name AS GenreName,
m.Name AS MediaTypeName
FROM tracks t 
JOIN albums a USING(AlbumId)
JOIN artists ar USING(Artistid)
JOIN genres g USING(GenreId)
JOIN media_types m USING(MediaTypeId)
WHERE g.Name = 'Rock' AND Milliseconds >= 600000
ORDER BY g.Name ASC;