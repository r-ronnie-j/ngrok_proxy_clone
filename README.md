## How will the proxy work?
- A proxy server that will run in remote server
- A proxy client that will run in local machine

## Proxy Client
- Proxy Client is a command line application that takes port as argument
- Proxy Client listens to a port
- Proxy Client communicates with the proxy server to get connection string for the        communication along with the port
- Proxy Client receives request from Proxy server and forwards the request back to the actual local server.

## Proxy Server
- Proxy server accepts the connection request from the client and generates a unique uuid from client and stores the ip address, port and uuid of client in database
- Proxy server creates a connection string with uuid in it.
- When new request comes from some web page to consume target api proxy server extracts uuid from the url. Finds out the corrosponding proxy client and forwards the request to it. The response of proxy server is forwarded back.



 