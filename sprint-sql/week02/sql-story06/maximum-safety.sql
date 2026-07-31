BEGIN TRANSACTION;

INSERT INTO artists (name)
VALUES ('Acquired Records');

UPDATE albums
SET ArtistId = (SELECT ArtistId FROM artists WHERE name = 'Acquired Records')
WHERE ArtistId IN (
    SELECT ArtistId
    FROM albums
    GROUP BY ArtistId
    HAVING COUNT(AlbumId) < 2
);

UPDATE tracks
SET UnitPrice = UnitPrice * 0.80
WHERE TrackId IN (
    SELECT TrackId
    FROM albums
    JOIN tracks ON albums.AlbumId = tracks.AlbumId
    WHERE albums.ArtistId = (SELECT ArtistId FROM artists WHERE name = 'Acquired Records')
);

DELETE FROM artists
WHERE ArtistId NOT IN (
    SELECT ArtistId
    FROM albums
    GROUP BY ArtistId
    HAVING COUNT(AlbumId) > 0
);

COMMIT;
