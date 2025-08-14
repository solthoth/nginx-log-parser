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