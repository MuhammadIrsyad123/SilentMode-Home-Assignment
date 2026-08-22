## Instant Execution Guide (No Go Installation Required)

I have pre-compiled the system binaries for maximum convenience. Follow these steps to run the ecosystem instantly:

### 1. Open Two Separate Terminals
Clone the repository, open two independent terminal windows on your machine, and navigate to the project root directory.

### 2. Start the Backend Server (Terminal 1)
Navigate into the `server` directory and launch the pre-compiled server engine:
```bash
cd server
server.exe
```
*The central orchestration matrix will initialize and begin listening on port `:6767`.*

### 3. Start the Restaurant Client (Terminal 2)
Navigate into the `client` directory and launch the pre-compiled edge client worker:
```bash
cd client
client.exe
```
*The client automatically boots up, establishes an outbound status heartbeat, and stands by for download instructions.*

---

## Testing the Architecture

To trigger the on-demand download process, you can use either a standard Web Browser or a Command-Line Interface (CLI). 

> 📌 **Note on Identification:** The pre-configured client ID for this build is **`Irsyad01`**. The download trigger must target this exact ID; using any other identifier will result in a client-offline error.

### Option A: Trigger via Web Browser API Call
Open your web browser of choice, paste the following link directly into your address bar, and hit **Enter**:
```text
http://localhost:6767/trigger/Irsyad01
```
*Your browser will instantly display a clean JSON confirmation message.*

### Option B: Trigger via Terminal CLI
Open a third terminal window and execute a standard network query using `curl`:
```bash
curl http://localhost:6767/trigger/Irsyad01
```

---

## 📊 Verification & Results

Once the trigger is fired, look closely at your running terminal windows:
1. **The Client Terminal** will immediately log: `Browser trigger detected! Streaming 100MB file straight to server...`
2. **The Server Terminal** will log the incoming payload chunks and print a success message with the exact number of bytes safely recorded to disk.

 **File Destination:** Navigate into your local `server/` workspace directory. You will find a freshly generated binary file named:
```text
downloaded_Irsyad01.bin
```
*This file will weigh around 100MB, proving that the stream transfer pipeline completed flawlessly with a flat, optimized RAM footprint.*
