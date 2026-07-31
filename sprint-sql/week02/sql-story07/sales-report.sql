select
    strftime('%Y-%m', outer_invoices.InvoiceDate) as YearAndMonth,
    genres.Name,
    invoice_items.UnitPrice as TotalSales,
    Count(DISTINCT outer_invoices.CustomerId) as UniqueCustomers,
    Round(AVG(invoice_items.UnitPrice),2) as AveragePerSale,
    tracks.Name as TopTrack
from  genres 
    join tracks on tracks.GenreId = genres.GenreId
    join invoice_items on invoice_items.TrackId = tracks.TrackId
    join invoices as outer_invoices on outer_invoices.InvoiceId = invoice_items.InvoiceId
GROUP by
  YearAndMonth, genres.GenreId
HAVING
    Sum(invoice_items.Quantity) = (
        select MAX(total_quatity) 
            from(
                select SUm(ii2.Quantity) as total_quatity
                    from invoice_items ii2
                join tracks t2 on ii2.TrackId = t2.TrackId
                join invoices i2 on i2.InvoiceId = ii2.InvoiceId
            where
                strftime('%Y-%m', outer_invoices.InvoiceDate) = strftime('%Y-%m', i2.InvoiceDate) and t2.GenreId = genres.GenreId GROUP BY t2.TrackId))
order by YearAndMonth desc, TotalSales desc, genres.Name desc;