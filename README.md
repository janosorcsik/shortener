# URL shortener in GO

This URL shortener stores code-URL key-value pairs in memory using maps.

For faster lookups, it uses two maps: one indexed by short code, and another indexed by the original URL.

The application includes two middleware functions to log incoming requests and measure request durations.

## Future Improvements

- Implement real HTTP redirects
- Use a real database
- Create unit and integration tests
- Run the app in a Docker container	
- Deploy to a cloud provider