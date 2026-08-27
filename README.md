## MCP Transport Stability Monitor

### The Problem
Developers building agentic AI systems, especially those integrating with Message Control Protocol (MCP) servers in environments like desktop applications (e.g., Codex) or WSL, frequently encounter "invalid transport" or "server transport closed unexpectedly" errors. These errors lead to fundamental instability, preventing agents from creating new chats, resuming threads, or maintaining persistent communication. This indicates a critical flaw in the underlying communication layer, often related to network stability, resource management, or incorrect protocol handling.

### Why this Project Shape/Stack?
This prototype is a Go service designed to act as a **proxy and monitor** for MCP server connections. Go was chosen for its excellent concurrency primitives, robust network programming capabilities, and the ease with which it can be deployed as a standalone binary or containerized service. This allows us to:
1. **Intercept and Log:** Transparently proxy MCP traffic, logging connection events, errors, and disconnections to provide detailed insights into *when* and *why* transport issues occur.
2. **Resilience Testing:** Allow for configurable "flakiness" to simulate network instability, helping developers test agent resilience and reproduce hard-to-catch transport errors.
3. **Provider Agnostic:** Since it operates at the network transport layer, it's entirely agnostic to the specific agent implementation or LLM provider. It focuses solely on the MCP communication itself.
4. **Minimal Overhead:** Go's efficiency ensures the proxy adds minimal latency while providing valuable diagnostic information.

This is not an MCP server itself, but a tool *in front of* an existing MCP server to diagnose its stability.

### Setup and Usage (Zero API Keys Required)

This project does not involve LLMs directly, focusing purely on network transport stability. Therefore, no API keys are needed.

1.  **Install Go:** If you don't have Go installed, download it from [golang.org/dl](https://golang.org/dl/).
2.  **Clone the repository:**
    ```bash
    git clone <this-repo-url>
    cd <this-repo-directory>
    ```
3.  **Build the monitor:**
    ```bash
    go build -o mcp-monitor main.go
    ```
4.  **Run the monitor:**
    First, ensure you have an MCP server running somewhere. For this example, let's assume your MCP server is listening on `localhost:8080`.

    Now, run the `mcp-monitor` to listen on `localhost:9000` and proxy to your actual MCP server:

    ```bash
    ./mcp-monitor --listen-addr ":9000" --target-addr "localhost:8080"
    ```
    You will see logs indicating the proxy starting.

5.  **Configure your agent:**
    Modify your agent's configuration to connect to `localhost:9000` instead of `localhost:8080`.
    For example, if your agent usually connects to `ws://localhost:8080/mcp`, change it to `ws://localhost:9000/mcp`.

6.  **Observe logs:**
    As your agent connects and communicates, the `mcp-monitor` will print detailed logs about connection attempts, successful connections, data transfer, and crucially, any transport errors or unexpected closures. This will help you pinpoint when and why your agent experiences communication issues.

#### Simulating Instability (Optional)
To test your agent's resilience, you can introduce artificial "flakiness" by specifying a `disconnect-chance` (a float between 0 and 1, representing the probability of a client connection being abruptly closed on any message).

```bash
./mcp-monitor --listen-addr ":9000" --target-addr "localhost:8080" --disconnect-chance 0.1
```
This command will cause a 10% chance for any client connection to be forcefully closed after receiving a message, simulating an unstable network or server.

### Optional Real-LLM Adapter
This project does not include an LLM adapter as its scope is purely network transport monitoring, independent of LLM content or behavior.
