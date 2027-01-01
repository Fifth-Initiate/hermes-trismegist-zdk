# Zoe native Hermes integration

This public source release contains the English Magic punch-card computer. On compatible Linux with Python 3, make and PyYAML, install into an explicitly chosen Hermes home:

    python3 zoe-native/install.py --home /absolute/path/to/hermes/home

Existing separately installed Bowery and native-rnk MCP services, provider credentials, permissions and unrelated settings are retained. The private service implementations and data are not included. If those services are already configured, the standard MCP client can start all three; otherwise only the public Magic service is started:

    python3 zoe-native/activate.py --home /absolute/path/to/hermes/home

Python MCP client package required for activation. No hosted service is modified.
