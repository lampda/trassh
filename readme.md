ctrl p in insert mode opens the cmp manually

simple ssh implementation in golang called trassh (cuz should not be used in production but i dare you!)

another project idea: small loggin package where u can specify where is the output going:3, like a file or stdout or idk a server endpoint?

another one would be trying to implement a simple bytes package like the one in the standard lib binary would be the one i actually wanna do, it would be kinda cool and awesom

https://github.com/TyrenDe/SSHServer/wiki/003:-Listening-for-Connections
https://www.netburner.com/learn/introduction-to-the-ssh-protocol/

tcp server in go but is small?
https://opensource.com/article/18/5/building-concurrent-tcp-server-go

I have read the full RFC, and I know that most of the SSH data is sent as raw byte data and will require special processing, but until we should read from the socket for the first [CR][LF] and save this value off. Once we have received that, we'll then need to start reading the socket as a binary data stream.

La mayoria de la informacion en SSH es enviada como `raw byte data` y requerira procesamiento especial, pero debemos de leer del socket hasta encontrar el [CR][LF] y guardar este valor (se refiere a guardar todos los bytes leidos hasta el momento creo), y luego de eso necesitamos empezar a leer el socket como un `binary data stream`

i have a couple of questions regarding this code, 
the first one being it reads 8 bytes from the socket, which contains the packet_length (4 bytes) and the padding_length (1 byte)

why then is required to calculate

the bytes to read, if the packetLength itself is `the length of the packet in bytes, not including 'mac' or the 'packet_length' field itself.`, so, if that is the case why is it necessary to remove the `blockSize + 4`, and even then, why is this necessary, the socket.Receive() shouldn't offset the stream from the last position it was when it was read?

`
```cs
uint bytesToRead = packetLength - blockSize + 4;
```

and also this, why is needed to substract one also, like if packetLength is 7 and the paddingLength is 2, the payload length should be 5, althought this variable remains unused til later i guess
```cs
uint payloadLength = packetLength - paddingLength - 1;
```

this all comes from a golang perspective dev, im trying to implement this in golang, and i don't really know if some functions work the same way they do in go (specially the Receive)

thanks ^^

 src:https://github.com/TyrenDe/SSHServer/wiki/008:-Reading-a-Packet

uint32     packet_length
byte         padding_length
byte[n1]   payload; n1 = packet_length - padding_length - 1
byte[n2]  random padding; n2 = padding_length
byte[m]   mac (Message Authentication Code - MAC); m = mac_length

```cs
namespace SSHServer.Packets
{
    public abstract class Packet
    {
        // https://tools.ietf.org/html/rfc4253#section-6.1
        public const int MaxPacketSize = 35000;

        private static int s_PacketHeaderSize = 5;

        public static Packet ReadPacket(Socket socket)
        {
            if (socket == null)
                return null;

            // TODO: Get the block size based on the ClientToServer cipher
            uint blockSize = 8;

            // We must have at least 1 block to read
            if (socket.Available < blockSize)
                return null;  // Packet not here

            byte[] firstBlock = new byte[blockSize];
            int bytesRead = socket.Receive(firstBlock);
            if (bytesRead != blockSize)
                throw new Exception("Failed to read from socket.");

            // TODO: Decrypt the block using the ClientToServer cipher

            uint packetLength = 0;
            byte paddingLength = 0;
            using (ByteReader reader = new ByteReader(firstBlock))
            {
                // uint32    packet_length
                // packet_length
                //     The length of the packet in bytes, not including 'mac' or the
                //     'packet_length' field itself.
                packetLength = reader.GetUInt32();
                if (packetLength > MaxPacketSize)
                    throw new Exception($"Client tried to send a packet bigger than MaxPacketSize ({MaxPacketSize} bytes): {packetLength} bytes");

                // byte      padding_length
                // padding_length
                //    Length of 'random padding' (bytes).
                paddingLength = reader.GetByte();
            }

            // byte[n1]  payload; n1 = packet_length - padding_length - 1
            // payload
            //    The useful contents of the packet.  If compression has been
            //    negotiated, this field is compressed.  Initially, compression
            //    MUST be "none".
            uint bytesToRead = packetLength - blockSize + 4;

            byte[] restOfPacket = new byte[bytesToRead];
            bytesRead = socket.Receive(restOfPacket);
            if (bytesRead != bytesToRead)
                throw new Exception("Failed to read from socket.");

            // TODO: Decrypt the blocks using the ClientToServer cipher

            uint payloadLength = packetLength - paddingLength - 1;
            byte[] fullPacket = firstBlock.Concat(restOfPacket).ToArray();

            // TODO: Track total bytes read

            byte[] payload = fullPacket.Skip(s_PacketHeaderSize).Take((int)(packetLength - paddingLength - 1)).ToArray();

            // TODO: Keep track of the received packet sequence (used for MAC)

            // TODO: Read MAC if present

            // TODO: Decompress the payload if necessary

            using (ByteReader packetReader = new ByteReader(payload))
            {
                // TODO: Create a packet object and return it
            }

            return null;
        }
    }
}
```
