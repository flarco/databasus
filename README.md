<div align="center">
  <img src="assets/logo.svg" style="margin-bottom: 20px;" alt="Databasus Logo" width="250"/>

  <h3>Database backup solution</h3>
  <p>Free, open source and self-hosted solution for automated database backups. Supports PostgreSQL and ClickHouse with multiple storage options and notifications</p>
  
  <!-- Badges -->
  [![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
  [![Docker Pulls](https://img.shields.io/docker/pulls/flarco/databasus?color=brightgreen)](https://hub.docker.com/r/flarco/databasus)
  [![Platform](https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-lightgrey)](https://github.com/flarco/databasus)
  
  [![PostgreSQL](https://img.shields.io/badge/PostgreSQL-13%20%7C%2014%20%7C%2015%20%7C%2016%20%7C%2017%20%7C%2018-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
  [![ClickHouse](https://img.shields.io/badge/ClickHouse-22.3%20%7C%2022.8%20%7C%2023.3%20%7C%2023.8%20%7C%2024.3-FFCC01?logo=clickhouse&logoColor=black)](https://clickhouse.com/)
  [![Self Hosted](https://img.shields.io/badge/self--hosted-yes-brightgreen)](https://github.com/flarco/databasus)
  [![Open Source](https://img.shields.io/badge/open%20source-❤️-red)](https://github.com/flarco/databasus)
  
  <p>
    <a href="#-features">Features</a> •
    <a href="#-installation">Installation</a> •
    <a href="#-usage">Usage</a> •
    <a href="#-license">License</a> •
    <a href="#-contributing">Contributing</a>
  </p>

  <p style="margin-top: 20px; margin-bottom: 20px; font-size: 1.2em;">
    <a href="https://postgresus.com" target="_blank"><strong>🌐 Databasus website</strong></a>
  </p>
  
  <img src="assets/dashboard.svg" alt="Databasus Dashboard" width="800"/>
  
 
</div>

---

## ✨ Features

### 🔄 **Scheduled Backups**

- **Flexible scheduling**: hourly, daily, weekly, monthly
- **Precise timing**: run backups at specific times (e.g., 4 AM during low traffic)
- **Smart compression**: 4-8x space savings with balanced compression (~20% overhead)

### 🗄️ **Multiple Storage Destinations**

- **Local storage**: Keep backups on your VPS/server
- **Cloud storage**: S3, Cloudflare R2, Google Drive, NAS, Dropbox and more
- **Secure**: All data stays under your control

### 📱 **Smart Notifications**

- **Multiple channels**: Email, Telegram, Slack, Discord, webhooks
- **Real-time updates**: Success and failure notifications
- **Team integration**: Perfect for DevOps workflows

### 🗄️ **Database Support**

**PostgreSQL:**
- **Multiple versions**: PostgreSQL 13, 14, 15, 16, 17 and 18
- **SSL support**: Secure connections available
- **Easy restoration**: One-click restore from any backup

**ClickHouse:**
- **LTS versions**: ClickHouse 22.3, 22.8, 23.3, 23.8, 24.3
- **Native BACKUP/RESTORE**: Uses ClickHouse built-in commands for optimal performance
- **Secure connections**: Native protocol support (port 9000/9440)
- **Version compatibility**: Automatic validation during restore

### 🐳 **Self-Hosted & Secure**

- **Docker-based**: Easy deployment and management
- **Privacy-first**: All your data stays on your infrastructure
- **Open source**: MIT licensed, inspect every line of code

### 📦 Installation

You have three ways to install Databasus:

- Script (recommended)
- Simple Docker run
- Docker Compose setup

<img src="assets/healthchecks.svg" alt="Databasus Dashboard" width="800"/>

---

## 📦 Installation

You have three ways to install Databasus: automated script (recommended), simple Docker run, or Docker Compose setup.

### Option 1: Automated Installation Script (Recommended, Linux only)

The installation script will:

- ✅ Install Docker with Docker Compose(if not already installed)
- ✅ Set up Databasus
- ✅ Configure automatic startup on system reboot

```bash
sudo apt-get install -y curl && \
sudo curl -sSL https://raw.githubusercontent.com/flarco/databasus/refs/heads/main/install-postgresus.sh \
| sudo bash
```

### Option 2: Simple Docker Run

The easiest way to run Databasus with embedded PostgreSQL:

```bash
docker run -d \
  --name postgresus \
  -p 4005:4005 \
  -v ./databasus-data:/databasus-data \
  --restart unless-stopped \
  flarco/databasus:latest
```

This single command will:

- ✅ Start Databasus
- ✅ Store all data in `./databasus-data` directory
- ✅ Automatically restart on system reboot

### Option 3: Docker Compose Setup

Create a `docker-compose.yml` file with the following configuration:

```yaml
version: "3"

services:
  postgresus:
    container_name: postgresus
    image: flarco/databasus:latest
    ports:
      - "4005:4005"
    volumes:
      - ./databasus-data:/databasus-data
    restart: unless-stopped
```

Then run:

```bash
docker compose up -d
```

---

## 🚀 Usage

1. **Access the dashboard**: Navigate to `http://localhost:4005`
2. **Add first DB for backup**: Click "New Database" and follow the setup wizard
3. **Configure schedule**: Choose from hourly, daily, weekly or monthly intervals
4. **Set database connection**: Enter your PostgreSQL credentials and connection details
5. **Choose storage**: Select where to store your backups (local, S3, Google Drive, etc.)
6. **Add notifications** (optional): Configure email, Telegram, Slack, or webhook notifications
7. **Save and start**: Databasus will validate settings and begin the backup schedule

### 🔑 Resetting Admin Password

If you need to reset the admin password, you can use the built-in password reset command:

```bash
docker exec -it postgresus ./main --new-password="YourNewSecurePassword123"
```

---

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 🤝 Contributing

Contributions are welcome! Read [contributing guide](contribute/readme.md) for more details, prioerities and rules are specified there. If you want to contribute, but don't know what and how - message me on Telegram [@rostislav_dugin](https://t.me/rostislav_dugin)
