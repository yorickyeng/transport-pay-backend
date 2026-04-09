#!/bin/sh

# Create log directories
mkdir -p /var/log/nginx
mkdir -p /var/log/api
mkdir -p /var/log/supervisor

# Create SQLite database directory if needed
mkdir -p /app

# Start supervisord
exec /usr/bin/supervisord -c /etc/supervisord.conf
