INSERT INTO playlist_track(Playlistid, Trackid)
SELECT 
(SELECT Playlistid 
FROM playlists 
WHERE name = 'Classical'),
Trackid
FROM tracks 
WHERE Genreid = (
    SELECT Genreid 
    FROM genres 
    WHERE name = 'Rock')
AND Milliseconds > 300000;