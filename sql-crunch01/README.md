# Library Management System

---

### Learning Objectives
- **Database Design**: Understanding how to structure a database schema for a real-world application.
- **SQL Fundamentals**: Mastering core SQL operations, including table creation, data insertion, and query execution.
- **Data Analysis**: Using SQL queries for data retrieval, aggregation, and filtering.
- **Data Integrity**: Applying constraints and relationships to ensure logical consistency.

---

### Abstract
**Library Management System** is a project designed to simulate the development of a database for managing a library's catalog and borrowing activities. The system digitizes library records, enabling the tracking of books, authors, genres, patrons, and loans. By implementing this project, you will gain hands-on experience in database design, SQL scripting, and data management while addressing practical challenges in maintaining data consistency and query optimization.

This project focuses on essential database principles:
- **Books**: Information on library items, including titles, authors, and genres.
- **Patrons**: Details about library members and their interactions with the system.
- **Loans**: Tracking borrowed items, including due dates and returns.
- **SQL Queries**: Retrieving and analyzing data to generate insights.

---

### Context
Libraries rely on efficient systems to manage their catalogs and borrowing activities. A Library Management System provides:
- **Catalog Management**: Organizing books by authors, genres, and publication details.
- **Borrowing System**: Tracking loans and returns.
- **Data Integrity**: Ensuring relationships between entities like books and patrons are consistent.

This project replicates these functionalities in SQLite3, offering practical experience in:
1. **Database Schema Design**: Structuring data into logical entities with appropriate relationships.
2. **SQL Querying**: Executing operations like filtering, aggregation, and nested queries.
3. **Data Management**: Maintaining data consistency and integrity through constraints.

---

### Features
- **Books**: Store and manage book details (e.g., title, author, genre, year of publication).
- **Patrons**: Manage member details such as contact information.
- **Loans**: Monitor borrowing activities, including loan and return dates.
- **Authors**: Track author information and their associated works.
- **Genres**: Classify books into categories with descriptions.
- **Queries**:
  - Retrieve data (e.g., all books published after 2000).
  - Perform aggregations (e.g., count books by author).
  - Execute advanced operations (e.g., find overdue loans).

---

### Installation
Ensure you have **SQLite3** installed on your system.

1. **Clone the Repository**:
   ```bash
   git clone https://github.com/yourusername/sql-crunch01
   cd sql-crunch01
   ```

2. **Create the Database**:
   Run the following command to set up the database schema:
   ```bash
   sqlite3 library.db < create_tables.sql
   ```

3. **Insert Sample Data**:
   Populate the database with sample records:
   ```bash
   sqlite3 library.db < insert_data.sql
   ```

4. **Execute Queries**:
   Run the provided queries in `queries.sql` using:
   ```bash
   sqlite3 library.db < queries.sql
   ```

---

### Usage
- **Database Setup**: Use the provided `create_tables.sql` and `insert_data.sql` scripts to initialize and populate the database.
- **Query Execution**: Use `queries.sql` to retrieve and analyze data.
- **Customization**: Modify or extend the schema and queries as needed for additional functionality.

---

This project provides a strong foundation in database management and SQL scripting, equipping you with practical skills for real-world applications.