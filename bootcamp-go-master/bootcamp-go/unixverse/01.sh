cut -d, -f1 movies.csv > kolonka1
cut -d, -f2 movies.csv > kolonka2
cut -d, -f3 movies.csv > kolonka3
cut -d, -f4 movies.csv > kolonka4
cut -d, -f5 movies.csv > kolonka5
paste -d, kolonka2 kolonka3 kolonka4 > temp.csv

cat temp.csv
