# Nginx Log Parser

Simple program that takes in an input file as a parameter, and spits out the following results:

* Number of `Success` status codes
* Number of `Client Error` status codes
* Number of `Server Error` status codes
* Total amount of data transfered
* Number of request per unique path.

## Requirements

1. The program should take in as a command line argument the file name
1. The program should work with any log file that matches the specified format

### Log Format

```JSON
{
    "time": "", 
    "remote_ip": "", 
    "remote_user": "", 
    "request": "", 
    "response": 200, 
    "bytes": 0, 
    "referrer": "", 
    "agent": ""
}
```

# Results

Using the sample `access.log` file, analysis showed traffic reaching three distinct paths with varying HTTP methods (GET and HEAD). Out of a total of 51,462 web requests, only 34% were successful. No immediate pattern was found to explain the high client failure rate, though it is possible that a server-side rate limit was causing excess requests to be redirected to 404 responses.

Console output:

```vim
Log file: access.log
Log analysis results:
Success status codes: 17544
Client error status codes: 33918
Server error status codes: 0
Bytes sent: 32 GB
Request: GET /downloads/product_3 HTTP/1.1, Count: 73
Request: GET /downloads/product_1 HTTP/1.1, Count: 30272
Request: GET /downloads/product_2 HTTP/1.1, Count: 21034
Request: HEAD /downloads/product_1 HTTP/1.1, Count: 13
Request: HEAD /downloads/product_2 HTTP/1.1, Count: 70
```