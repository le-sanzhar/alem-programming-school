# triple-s

## Learning Objectives
- **HTTP:** Understanding the fundamentals of the HyperText Transfer Protocol.
- **Basic Networking Concepts:** Grasping essential networking principles.
- **REST API:** Designing and implementing RESTful APIs.

## Abstract
**triple-s** is a tool designed to implement a simplified version of Amazon S3 (Simple Storage Service) object storage. It provides a REST API that allows clients to interact with the storage system, enabling core functionalities such as creating and managing buckets, uploading, retrieving, and deleting files, and handling object metadata. This project demonstrates key concepts of RESTful API design, basic networking, and data management, offering a practical foundation for understanding cloud storage solutions.

## Context
Cloud storage systems like Amazon S3 offer scalable, reliable, and low-latency data storage accessible from anywhere. They organize data into "buckets" that contain "objects" (files) with associated metadata. **triple-s** is a simplified version of S3, providing hands-on experience with these core principles. It focuses on essential features:
- **Buckets:** Containers that hold objects.
- **Objects:** Files stored within buckets, along with metadata such as size, type, and timestamps.
- **REST API:** HTTP-based operations for creating buckets, uploading files, and retrieving data.
- **XML Responses:** API responses conform to the Amazon S3 XML specification.

By building **triple-s**, you'll explore how storage solutions handle data transfer, manage requests, and more, covering topics like RESTful API design and networking fundamentals.

## Features
- **Bucket Management:** Create, list, and delete storage buckets.
- **Object Operations:** Upload, retrieve, and delete objects within buckets.
- **Metadata Handling:** Manage and store metadata for both buckets and objects.
- **XML Compliance:** Ensure all API responses adhere to Amazon S3 XML specifications.
- **Graceful Error Handling:** Return appropriate HTTP status codes and messages for various error scenarios.

## Installation
Ensure you have [Go](https://golang.org/dl/) installed on your system.

1. **Clone the Repository:**
    ```bash
    git clone https://github.com/yourusername/triple-s.git
    cd triple-s
    ```

2. **Build the Application:**
    ```bash
    go build -o triple-s .
    ```

## Usage
Run the application with the desired port and directory for storage.

```bash
./triple-s -port 8080 -dir data