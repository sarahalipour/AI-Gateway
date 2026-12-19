# 🚀 Mini AI Gateway

### A Hands-on Educational Project for Understanding AI Gateway Architecture with Go

**Learn how an AI Gateway works --- without requiring an external LLM
API key, a paid API subscription, or a real AI model connection.**

Mini AI Gateway is an educational backend project built with Go. It
implements a simplified AI Gateway request lifecycle, including client
authentication, rate limiting, timeout management, provider abstraction,
and usage tracking.

Instead of connecting to a commercial LLM service, this project uses a
**custom Mock LLM Provider** that simulates model responses. This makes
the Gateway runnable and testable locally without OpenAI, Gemini,
Anthropic, or any other external LLM credentials.

> **Important:** The project has its own demonstration API key for
> authenticating clients to the local Gateway. This is not an OpenAI API
> key or an LLM-provider credential. The Mock Provider does not perform
> real AI inference; it returns a simulated response.

------------------------------------------------------------------------

## 🎯 Project Motivation

AI Gateways sit between client applications and LLM providers. They can
centralize request handling, authentication, rate limiting, provider
communication, timeouts, usage monitoring, and other infrastructure
concerns.

I built this project from scratch as a practical way to understand these
concepts through Go backend development rather than relying entirely on
an existing Gateway framework.

A key design decision was to make the project independent of external
LLM services. I implemented a Mock Provider behind a Go interface so
that the Gateway's request-management components can be developed and
tested without spending money on API calls or managing provider
credentials.

**The focus is on learning and implementing the Gateway infrastructure
--- not on building or training an AI model.**

------------------------------------------------------------------------

## ✨ Implemented Features

### 1. HTTP Chat Completion API

A REST endpoint accepts a model name and prompt, then returns a JSON
response.

**Endpoint:** `POST /v1/chat/completions`

Example request:

``` json
{
  "model": "mock-gpt",
  "prompt": "Hello, how are you?"
}
```

Example response:

``` json
{
  "model": "mock-gpt",
  "reply": "Mock LLM response: Hello, how are you?",
  "tokens": 19
}
```

### 2. Custom Mock LLM Provider --- No External API Required

A custom Mock Provider simulates the behavior of an upstream LLM
service.

It supports: - Simulated model responses. - Configurable response
delay. - Basic prompt-length-based usage estimation. - Context
cancellation and timeout behavior.

The provider implements a `ChatProvider` interface. This separates
provider behavior from the HTTP handler and creates an extension point
for future real-provider adapters.

**The response is simulated locally. No actual LLM inference or external
API request takes place.**

### 3. Client API Key Authentication

HTTP middleware checks the `X-API-Key` request header before allowing
access to protected endpoints.

The local demonstration key is:

``` text
my-secret-key
```

This key authenticates a client to this local Gateway. It is not a
credential for OpenAI or any other LLM provider.

Requests with an invalid or missing key are rejected with
`401 Unauthorized`.

### 4. Token Bucket Rate Limiting

A client-based rate limiter is implemented using the Token Bucket
algorithm.

Default configuration: - Bucket capacity: **5 tokens** - Refill rate:
**0.5 tokens per second** - Each accepted request consumes **1 token**

The implementation uses `sync.Mutex` to protect shared limiter state
when concurrent requests arrive.

Requests that exceed the available token balance are rejected with
`429 Too Many Requests`.

### 5. Context and Timeout Management

The Gateway creates a request context with a **3-second timeout** before
calling the provider.

If the provider does not respond before the deadline, the request is
cancelled and the Gateway returns `504 Gateway Timeout`.

This simulates an important failure mode when an upstream model service
is slow or unresponsive.

### 6. Usage Tracking

An in-memory tracker records activity for each client key: - Total
requests that reach the chat handler. - Successful requests. - Failed
requests. - Estimated token usage. - Total handler latency.

A mutex protects the shared usage data from concurrent access.

**Scope note:** Requests rejected by authentication or rate-limiting
middleware do not reach the chat handler and therefore are not included
in the current usage statistics.

### 7. Usage Statistics API

Authenticated clients can retrieve their usage statistics.

**Endpoint:** `GET /v1/usage`

The endpoint returns the statistics associated with the API key supplied
in the request header.

------------------------------------------------------------------------

## 🏗️ Architecture

### Current Project Architecture

The implemented request lifecycle is:

``` text
                 Client Application
                         |
                         v
                  HTTP Request
                         |
                         v
              API Key Authentication
                         |
                         v
                  Rate Limiter
                         |
                         v
                   Chat Handler
                         |
                         v
                Context / Timeout
                         |
                         v
                  Mock Provider
                         |
                         v
               Simulated Response
                         |
                         v
                 Usage Tracking
                         |
                         v
                  JSON Response
```

The code separates the main responsibilities into packages:

-   `middleware`: client authentication and rate limiting.
-   `provider`: provider interface and Mock Provider implementation.
-   `usage`: in-memory usage statistics.
-   `cmd/gateway`: HTTP server setup, endpoint registration, and
    application wiring.

### How This Differs from a Production AI Gateway

This project implements a simplified Gateway core, but it is **not a
production-ready or fully featured AI Gateway**. Production systems
commonly need additional components for real provider connectivity,
multi-instance operation, reliability, security, and observability.

  -----------------------------------------------------------------------
  Area                    This educational        Typical production AI
                          project                 Gateway
  ----------------------- ----------------------- -----------------------
  LLM provider            Local Mock Provider; no One or more real
                          real inference          providers or
                                                  self-hosted models

  Provider abstraction    `ChatProvider`          Provider adapters with
                          interface               provider-specific
                                                  request/response
                                                  handling

  Provider credentials    Not required            Securely managed
                                                  provider credentials,
                                                  kept separate from
                                                  client keys

  Client authentication   One configured          Managed client
                          demonstration key       identities, key
                                                  rotation,
                                                  authorization, and
                                                  tenant isolation

  Rate limiting           In-memory Token Bucket  Often
                                                  shared/distributed rate
                                                  limiting, for example
                                                  with Redis

  Usage tracking          In-memory counters      Persistent usage
                                                  records, analytics, and
                                                  potentially billing

  Token accounting        Prompt byte length as a Provider-reported usage
                          rough estimate          or model-specific
                                                  tokenization

  Routing                 One configured provider Model/provider
                                                  selection and routing
                                                  policies

  Reliability             Basic request timeout   May include retries,
                                                  fallback, circuit
                                                  breakers, and provider
                                                  health checks

  Scaling                 Single-process          Multi-instance
                          in-memory state         deployment with shared
                                                  state and coordination

  Streaming               Not implemented         Often supports
                                                  streaming responses
                                                  such as Server-Sent
                                                  Events

  Observability           Basic HTTP behavior and Structured logs,
                          usage counters          metrics, tracing,
                                                  dashboards, and alerts
  -----------------------------------------------------------------------

A production architecture may look conceptually like this:

``` text
                    Client Applications
                            |
                            v
                     API Gateway Layer
                            |
                            v
                    Authentication
                            |
                            v
                    Authorization
                            |
                            v
                    Rate Limiting
                            |
                            v
                     Request Router
                            |
                +-----------+-----------+
                |           |           |
                v           v           v
             OpenAI       Gemini     Anthropic
                |           |           |
                +-----------+-----------+
                            |
                            v
                    Response Handling
                            |
                  +---------+---------+
                  |                   |
                  v                   v
             Usage / Billing       Observability
                  |                   |
                  v                   v
              Database          Logs / Metrics /
                                Distributed Tracing
```

This diagram is illustrative, not a claim that every production Gateway
uses exactly this design. Real architectures vary according to scale,
provider requirements, security model, and product scope.

### An Important Architectural Foundation: Provider Abstraction

The project defines a provider interface:

``` go
type ChatProvider interface {
    Chat(ctx context.Context, model, prompt string) (ChatResponse, error)
}
```

The HTTP handler depends on this interface rather than directly
depending on a specific LLM vendor.

The current implementation supplies a `MockProvider`. In a future
extension, separate adapters could implement the same interface for real
providers:

``` text
                    Chat Handler
                         |
                         v
                   ChatProvider
                         |
              +----------+----------+
              |          |          |
              v          v          v
           Mock       OpenAI     Other Provider
          Provider    Adapter      Adapter
```

This is an important separation of concerns: the Gateway's
request-handling logic can remain largely independent of the provider
implementation.

------------------------------------------------------------------------

## 📁 Project Structure

``` text
mini-ai-gateway/
│
├── cmd/
│   └── gateway/
│       └── main.go
│
├── internal/
│   ├── middleware/
│   │   ├── auth.go
│   │   └── ratelimit.go
│   │
│   ├── provider/
│   │   └── mock.go
│   │
│   └── usage/
│       └── tracker.go
│
└── go.mod
```

  -----------------------------------------------------------------------
  Package                             Responsibility
  ----------------------------------- -----------------------------------
  `cmd/gateway`                       Application entry point, HTTP
                                      server, routes, and dependency
                                      wiring

  `internal/middleware`               API key authentication and Token
                                      Bucket rate limiting

  `internal/provider`                 Provider interface and Mock
                                      Provider

  `internal/usage`                    Thread-safe, in-memory usage
                                      tracking
  -----------------------------------------------------------------------

------------------------------------------------------------------------

## 🛠️ Technologies and Concepts

-   **Go (Golang)**
-   HTTP Server and REST API
-   HTTP Middleware
-   Interfaces and provider abstraction
-   Go `context` and cancellation
-   Timeout management
-   Concurrency and `sync.Mutex`
-   Token Bucket rate-limiting algorithm
-   JSON encoding and decoding

------------------------------------------------------------------------

## ⚡ Getting Started

### Prerequisites

-   Go 1.18 or later
-   Git

No external LLM API key, paid API subscription, database, or third-party
model service is required for the current implementation.

### 1. Clone the repository

``` bash
git clone <YOUR_REPOSITORY_URL>
cd mini-ai-gateway
```

Replace `<YOUR_REPOSITORY_URL>` with the URL of your GitHub repository.

### 2. Run the Gateway

``` bash
go run cmd/gateway/main.go
```

The server starts at:

``` text
http://localhost:8080
```

------------------------------------------------------------------------

## 🧪 Testing the API

### Chat Completion

``` bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "X-API-Key: my-secret-key" \
  -d '{"model":"mock-gpt","prompt":"Hello Gateway"}'
```

### Usage Statistics

``` bash
curl -X GET http://localhost:8080/v1/usage \
  -H "X-API-Key: my-secret-key"
```

### Authentication

Send a request with an invalid key. The Gateway should respond with:

``` text
401 Unauthorized
```

### Rate Limiting

Send six requests concurrently using the same key after allowing the
bucket to refill. With the default capacity of five tokens, five
requests should be accepted and the sixth should be rejected with:

``` text
429 Too Many Requests
```

### Timeout

The Mock Provider has a configurable delay. If its delay exceeds the
Gateway's three-second request timeout, the request should return:

``` text
504 Gateway Timeout
```

------------------------------------------------------------------------

## ⚠️ Scope and Limitations

This is an educational MVP intended to demonstrate core Gateway
concepts. It is not designed for production deployment in its current
form.

Current limitations include:

-   The Mock Provider does not perform real AI inference.
-   No external LLM provider is connected.
-   The demonstration client API key is hardcoded and is not suitable
    for production security.
-   Usage statistics and rate-limiter state are held in memory and reset
    when the process restarts.
-   Rate limiting is local to one process, not shared across multiple
    Gateway instances.
-   Token usage is estimated with `len(prompt)`, which counts bytes
    rather than actual model tokens.
-   Requests rejected before reaching the chat handler are not included
    in its usage tracker.
-   Provider routing, retries, fallback, streaming, persistent storage,
    and billing are not implemented.

These limitations keep the project small and easy to run while leaving
clear directions for future development.

------------------------------------------------------------------------

## 🔮 Possible Future Improvements

-   Add real LLM provider adapters.
-   Support multiple providers and model-based routing.
-   Add Redis for shared rate limiting.
-   Persist usage statistics in PostgreSQL.
-   Implement streaming responses.
-   Add retry, fallback, and circuit-breaker mechanisms.
-   Improve client key management and authorization.
-   Add structured logging, metrics, and distributed tracing.

------------------------------------------------------------------------

## 📚 Learning Outcomes

By building this project, I practised and explored:

-   Designing a simplified AI Gateway request lifecycle.
-   Building REST endpoints with Go.
-   Structuring a Go application into packages.
-   Implementing authentication and middleware.
-   Applying the Token Bucket algorithm.
-   Handling concurrent access to shared state safely.
-   Using interfaces to decouple provider logic.
-   Managing request deadlines and cancellation with `context`.
-   Tracking request outcomes, estimated usage, and latency.
-   Testing HTTP status codes and concurrent requests.

**The central learning goal was to build the Gateway infrastructure
independently and simulate the LLM layer, so that the project can be
explored without external API credentials or usage costs.**

------------------------------------------------------------------------

## 👩‍💻 Author

**Sarah Alipour**



------------------------------------------------------------------------

*Built as a hands-on educational project to explore the foundations of
AI Infrastructure and Go backend engineering.*
