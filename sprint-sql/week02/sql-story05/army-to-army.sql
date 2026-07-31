SELECT p.Name AS PlaylistName, t.Name AS TrackName
FROM 
playlists p
JOIN playlist_track pt  ON pt.Playlistid = p.Playlistid  
JOIN  tracks t ON pt.Trackid = t.Trackid
ORDER BY p.Name, t.Name;
