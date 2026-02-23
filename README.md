# Minecraft Server Status Page
A simple web app I made for when I'm playing minecraft with friends.  
It allows anyone with the access key to just click a button to start my server PC via wake-on-LAN.  
The whole thing is intentionally kept very minimal, so the auth is very basic and it mostly just uses the Go standard library.

The `build-cross` scripts are used to build the executable for the Raspberry Pi's platform since that's what I run it on.

## Configuration
Configuration is set via the `config.json` file.
```JSON5
{
    // PC that's running the minecraft server
    // It should be configured to start the minecraft server automatically on boot
    "server": {
        "host": "hostname",
        "mac": "aa:bb:cc:dd:ee:ff"
    },
    // Key users need to provide once to be allowed access to the site
    "auth_key": "123456",
    // Token stored in a cookie to allow continued use after giving the auth key once
    "access_token": "0123456789abcdef",
    // Local address for the HTTP server to listen on
    "listen_address": "localhost:8000",
    // Number of seconds to wait for a successfull ping before declaring booting has failed
    "boot_timeout": 120,
    // Number of seconds to wait for a successfull server query before declaring mc starting has failed
    "mc_timeout": 120
}
```
