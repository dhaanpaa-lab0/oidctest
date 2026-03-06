# OIDC Test Application

A lightweight Go web application for testing OpenID Connect (OIDC) authentication flows with any OIDC-compliant identity provider, including Dex.

## Features

### 🔐 Authentication
- **Full OIDC/OAuth2 Support** - Authorization code flow with automatic provider discovery
- **Session Management** - In-memory session storage with automatic cleanup
- **Protected Routes** - Middleware-based authentication for all application routes
- **CSRF Protection** - State parameter validation for security

### 🎨 User Interface
- **Modern Dark Theme** - Bootswatch Slate theme with Bootstrap 5
- **Responsive Design** - Mobile-friendly layouts
- **Claims Viewer** - Inspect all OIDC claims returned by your provider
- **Web-Based Configuration** - Edit OIDC settings through a user-friendly interface

### 🔧 Configuration
- **Auto-Configuration Detection** - Redirects to config page if `.env` is missing or invalid
- **Visual Config Editor** - Web form with validation and helpful hints
- **Environment File Management** - Automatic `.env` backup before changes
- **Default Templates** - Pre-configured for Dex IDP

### 🐛 Debugging
- **Comprehensive Logging** - Detailed debug output for the entire OIDC flow
- **Discovery Endpoint Visibility** - See exactly what URLs are being used
- **Token Exchange Logging** - Track authorization code exchange and token validation
- **Claims Inspection** - View all returned claims in a formatted table

## Technology Stack

- **Language:** Go 1.25.4
- **Web Framework:** Chi v5 (HTTP router)
- **Templating:** Templ (type-safe HTML templates)
- **OIDC Library:** coreos/go-oidc v3
- **OAuth2:** golang.org/x/oauth2
- **Session Management:** gorilla/sessions
- **UI Framework:** Bootstrap 5 + Bootswatch Slate

## Installation

### Prerequisites

- Go 1.25.4 or higher
- An OIDC provider (Dex, Auth0, Keycloak, Okta, etc.)
- Templ CLI (for development)

### Quick Start

1. **Clone the repository:**
   ```bash
   git clone <your-repo-url>
   cd oidctest
   ```

2. **Build the application:**
   ```bash
   go build
   ```

3. **Run the application:**
   ```bash
   ./oidctest
   ```

4. **Configure OIDC settings:**
   - Navigate to `http://localhost:3000/admin/config`
   - Fill in your OIDC provider details
   - Click "Save Configuration"
   - Restart the application

## Configuration

### Environment Variables

The application uses a `.env` file for configuration. Required variables:

| Variable | Description | Example |
|----------|-------------|---------|
| `OIDC_ISSUER` | OIDC provider base URL | `http://localhost:5556/dex` |
| `OIDC_CLIENT_ID` | Client ID from your provider | `example-app` |
| `OIDC_CLIENT_SECRET` | Client secret | `your-secret-here` |
| `OIDC_REDIRECT_URI` | Callback URL | `http://localhost:3000/auth/callback` |
| `OIDC_SCOPES` | Space-separated scopes | `openid profile email` |
| `SESSION_SECRET` | Random secret (32+ chars) | `your-random-32-char-secret` |
| `SESSION_MAX_AGE` | Session lifetime (seconds) | `86400` |
| `PORT` | Server port | `3000` |

### Configuration Methods

#### Method 1: Web Interface (Recommended)
1. Start the application
2. Visit `http://localhost:3000/admin/config`
3. Fill in the form
4. Save and restart

#### Method 2: Manual .env File
1. Copy the example file:
   ```bash
   cp .env.example .env
   ```
2. Edit `.env` with your settings
3. Start the application

### Dex Configuration Example

For a local Dex instance running on port 5556:

```env
OIDC_ISSUER=http://localhost:5556/dex
OIDC_CLIENT_ID=example-app
OIDC_CLIENT_SECRET=ZXhhbXBsZS1hcHAtc2VjcmV0
OIDC_REDIRECT_URI=http://localhost:3000/auth/callback
OIDC_SCOPES=openid profile email groups
SESSION_SECRET=change-this-to-a-random-32-character-secret-please
SESSION_MAX_AGE=86400
PORT=3000
```

## Usage

### Starting the Application

```bash
./oidctest
```

The application will start and display debug information:

```
========================================
OIDC Configuration Debug Information
========================================
Issuer URL: http://localhost:5556/dex
Discovery endpoint will be: http://localhost:5556/dex/.well-known/openid-configuration
Client ID: example-app
Redirect URI: http://localhost:3000/auth/callback
Scopes: [openid profile email groups]
========================================
```

### Authentication Flow

1. **Visit:** `http://localhost:3000`
2. **Redirect:** Automatically redirected to login page
3. **Login:** Click "Login with OIDC"
4. **Provider:** Redirected to your OIDC provider
5. **Authenticate:** Enter credentials at provider
6. **Callback:** Redirected back to application
7. **Authenticated:** Access protected routes

### Available Routes

| Route | Description | Auth Required |
|-------|-------------|---------------|
| `/` | Home page | ✅ Yes |
| `/hello/{name}` | Dynamic greeting | ✅ Yes |
| `/claims` | View OIDC claims | ✅ Yes |
| `/auth/login` | Initiate login | ❌ No |
| `/auth/callback` | OIDC callback | ❌ No |
| `/auth/logout` | Logout | ❌ No |
| `/admin/config` | Configuration editor | ❌ No |

## Troubleshooting

### Common Issues

#### 404 Not Found during provider discovery

**Symptom:**
```
❌ OIDC provider discovery failed!
Error: 404 Not Found: 404 page not found
```

**Solution:**
- Verify the issuer URL matches your provider's configuration exactly
- For Dex, ensure `/dex` is included: `http://localhost:5556/dex`
- Test discovery manually: `curl http://your-issuer/.well-known/openid-configuration`

#### State mismatch error

**Symptom:**
```
❌ State mismatch: expected abc123, got xyz789
```

**Solution:**
- This is a CSRF protection failure
- Clear browser cookies and try again
- Ensure cookies are enabled in your browser

#### Session secret too short

**Symptom:**
```
SESSION_SECRET must be at least 32 characters
```

**Solution:**
- Generate a secure random secret:
  ```bash
  openssl rand -base64 32
  ```
- Update `SESSION_SECRET` in `.env`

#### Invalid redirect_uri

**Symptom:**
Provider shows "Invalid redirect_uri" error

**Solution:**
- Ensure `OIDC_REDIRECT_URI` in `.env` matches the registered callback URL in your provider
- For local development: `http://localhost:3000/auth/callback`
- Must be exact match (including protocol and port)

### Debug Logging

The application provides extensive logging for troubleshooting:

**Provider Discovery:**
```
✅ OIDC provider discovery successful!
========================================
Discovered OIDC Endpoints:
========================================
Authorization Endpoint: http://localhost:5556/dex/auth
Token Endpoint: http://localhost:5556/dex/token
========================================
```

**Login Flow:**
```
========================================
LOGIN: Redirecting to OIDC provider
========================================
Authorization URL: http://localhost:5556/dex/auth?client_id=...
State (for CSRF): abc123xyz...
========================================
```

**Callback Processing:**
```
========================================
CALLBACK: Received redirect from OIDC provider
========================================
Full callback URL: http://localhost:3000/auth/callback?code=...&state=...
✅ State validation successful
✅ Token exchange successful
✅ ID token verified and claims extracted
User ID (sub): 1234567890
Email: user@example.com
Name: John Doe
✅ Authentication successful! Session created.
========================================
```

## Development

### Prerequisites

- Go 1.25.4+
- Templ CLI: `go install github.com/a-h/templ/cmd/templ@latest`

### Building from Source

1. **Clone the repository:**
   ```bash
   git clone <your-repo-url>
   cd oidctest
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Generate templates:**
   ```bash
   templ generate
   ```

4. **Build:**
   ```bash
   go build
   ```

### Project Structure

```
oidctest/
├── main.go                 # Application entry point
├── auth/                   # Authentication package
│   ├── config.go          # Configuration management
│   ├── provider.go        # OIDC provider initialization
│   ├── handlers.go        # Login, callback, logout handlers
│   ├── middleware.go      # Authentication middleware
│   ├── session.go         # In-memory session store
│   └── admin.go           # Configuration editor
├── models/                # Data models
│   └── user.go           # User model
├── views/                 # Templ templates
│   ├── login.templ       # Login page
│   ├── layout.templ      # Base layout
│   ├── hello.templ       # Home page
│   ├── claims.templ      # Claims viewer
│   ├── config.templ      # Configuration editor
│   └── unauthorized.templ # Error page
├── .env                   # Configuration (gitignored)
├── .env.example          # Example configuration
├── go.mod                # Go module definition
└── README.md             # This file
```

### Making Changes

1. **Edit templates:** Modify `.templ` files in `views/`
2. **Regenerate:** Run `templ generate`
3. **Rebuild:** Run `go build`
4. **Test:** Run `./oidctest`

### Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Templ templates use Bootstrap 5 classes
- Log important events with appropriate emoji prefixes (✅, ❌, ⚠️)

## Security Considerations

### Production Deployment

- **HTTPS Only:** Use HTTPS in production (update `Secure` flag in session.go)
- **Strong Secrets:** Use cryptographically secure random values for `SESSION_SECRET`
- **Environment Variables:** Never commit `.env` file to version control
- **Session Storage:** Consider Redis for multi-instance deployments
- **Token Refresh:** Implement token refresh for long-running sessions

### Best Practices

1. **Session Secret:** Minimum 32 characters, randomly generated
2. **HTTPS:** Required for production OAuth2 flows
3. **Redirect URIs:** Whitelist specific callback URLs in your provider
4. **Scopes:** Request only necessary scopes
5. **Logging:** Avoid logging sensitive tokens in production

## Testing

### Manual Testing Checklist

- [ ] Configure OIDC settings via web interface
- [ ] Start application and verify discovery succeeds
- [ ] Visit home page, redirected to login
- [ ] Click "Login with OIDC"
- [ ] Authenticate at provider
- [ ] Redirected back, session created
- [ ] View claims at `/claims`
- [ ] Logout and verify session cleared
- [ ] Test with invalid state parameter (should fail)
- [ ] Test with missing config (should redirect to `/admin/config`)

### Testing with Dex

1. **Run Dex:**
   ```bash
   dex serve dex-config.yaml
   ```

2. **Configure application:**
   - Issuer: `http://localhost:5556/dex`
   - Client ID: `example-app`
   - Client Secret: `ZXhhbXBsZS1hcHAtc2VjcmV0`

3. **Test flow:**
   ```bash
   ./oidctest
   # Visit http://localhost:3000
   ```

## License

MIT

## Contributing

Contributions welcome from humans and bots! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Support

For issues and questions:
- GitHub Issues: [Your repo URL]
- Documentation: This README

## Acknowledgments

- Built with [Chi](https://github.com/go-chi/chi)
- Templates powered by [Templ](https://github.com/a-h/templ)
- OIDC via [coreos/go-oidc](https://github.com/coreos/go-oidc)
- UI styled with [Bootswatch Slate](https://bootswatch.com/slate/)
- Developed with [Claude Code](https://claude.ai/claude-code)
