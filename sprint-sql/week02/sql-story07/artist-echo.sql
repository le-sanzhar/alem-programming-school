WITH TrackSales AS (
   SELECT 
        t.TrackId,
        t.Name as TrackName,
        ar.Name,
        COUNT(ii.InvoiceLineId) as SaleCount,
        SUM(ii.Quantity) as TotalQuantity
    FROM tracks t
    JOIN albums al ON t.AlbumId = al.AlbumId
    JOIN artists ar ON al.ArtistId = ar.ArtistId
    LEFT JOIN invoice_items ii ON t.TrackId = ii.TrackId
    GROUP BY t.TrackId, t.Name, ar.ArtistId
)
select
    artists.Name,
    Count(Distinct tracks.TrackId) as TrackCount,
    count(Distinct albums.AlbumId) as AlbumCount,
    count(Distinct playlists.PlaylistId) as PlaylistCount,
    Round(Sum(invoice_items.Quantity*invoice_items.UnitPrice),2) as TotalRevenue,
    Round(Avg(tracks.UnitPrice),2) as AverageTrackPrice,
    (SELECT t2.Name 
     FROM tracks t2 
     JOIN invoice_items ii2 ON t2.TrackId = ii2.TrackId
     JOIN albums a2 ON t2.AlbumId = a2.AlbumId
     WHERE a2.ArtistId = artists.ArtistId
     GROUP BY t2.TrackId
     ORDER BY SUM(ii2.Quantity) DESC
     LIMIT 1) as TopTrack
from artists    
    join albums on albums.ArtistId = artists.ArtistId
    join tracks on tracks.AlbumId = albums.AlbumId
    left join playlist_track on tracks.TrackId = playlist_track.TrackId
    join playlists on playlists.PlaylistId = playlist_track.PlaylistId
    left join invoice_items on invoice_items.TrackId = tracks.TrackId
GROUP By
    artists.ArtistId
HAVING
    TrackCount >= 1
order by TotalRevenue desc LIMIT 50;