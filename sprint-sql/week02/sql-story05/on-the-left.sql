SELECT ar.ArtistId, ar.Name
FROM artists ar
LEFT JOIN albums a ON ar.ArtistId = a.ArtistId
WHERE a.AlbumId IS NULL;
