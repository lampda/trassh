ctrl p in insert mode opens the cmp manually

simple ssh implementation in golang called trassh (cuz should not be used in production but i dare you!)

another project idea: small loggin package where u can specify where is the output going:3, like a file or stdout or idk a server endpoint?

https://github.com/TyrenDe/SSHServer/wiki/003:-Listening-for-Connections
https://www.netburner.com/learn/introduction-to-the-ssh-protocol/

tcp server in go but is small?
https://opensource.com/article/18/5/building-concurrent-tcp-server-go

I have read the full RFC, and I know that most of the SSH data is sent as raw byte data and will require special processing, but until we should read from the socket for the first [CR][LF] and save this value off. Once we have received that, we'll then need to start reading the socket as a binary data stream.

La mayoria de la informacion en SSH es enviada como `raw byte data` y requerira procesamiento especial, pero debemos de leer del socket hasta encontrar el [CR][LF] y guardar este valor (se refiere a guardar todos los bytes leidos hasta el momento creo), y luego de eso necesitamos empezar a leer el socket como un `binary data stream`

