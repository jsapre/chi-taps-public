# Productionization Guide: ChiNotes on AWS

This document outlines the steps to deploy and productionize the ChiNotes application on AWS, specifically targeting EC2 with SQLite shards stored on EBS.

## 1. Infrastructure Architecture

- **Compute**: AWS EC2 (t3.medium or larger depending on load).
- **Storage**: Amazon EBS (SSD - gp3) for high IOPS.
- **Database**: SQLite with multi-threading support and sharding.
- **Reverse Proxy**: Nginx or AWS Application Load Balancer (ALB).
- **Email Service**: AWS SES for OTP delivery.

## 2. Deployment Steps

### A. EC2 Instance Setup

1. Launch an EC2 instance with Ubuntu Server or Amazon Linux.
2. Assign an IAM role with access to AWS SES and CloudWatch.
3. Attach an EBS volume (e.g., 20GB gp3) and mount it to `/data`.

   ```bash
   sudo mkfs -t xfs /dev/xvdf
   sudo mkdir /data
   sudo mount /dev/xvdf /data
   ```

### B. Environment Configuration

Create a `.env` file on the server with production secrets:

```env
DB_PATHS=/data/shard1.db,/data/shard2.db,/data/shard3.db
JWT_SECRET=super-secret-random-key
MASTER_KEY=your-aes-256-master-key
PORT=8080
LOG_FILE=/var/log/chinotes/app.log
LOG_LEVEL=info
USER_QUOTA=5242880
```

### C. SQLite Optimization for EBS

The application is already configured with WAL mode and synchronous=NORMAL. Ensure the underlying EBS volume has sufficient IOPS (gp3 provides 3000 by default).

### D. Systemd Service

Create `/etc/systemd/system/chinotes.service`:

```ini
[Unit]
Description=ChiNotes Backend
After=network.target

[Service]
User=www-data
WorkingDirectory=/opt/chinotes
ExecStart=/opt/chinotes/bin/server
Restart=always
EnvironmentFile=/opt/chinotes/.env

[Install]
WantedBy=multi-user.target
```

### E. Frontend Deployment

Deploy the Next.js application (chi-notes-next) as a static export or using a Node.js process manager like PM2 if SSR is needed.

## 3. Productionizing SQLite Sharding

- **Vertical Scaling**: Scale EBS volume size and IOPS as data grows.
- **Backup Strategy**: Use **Amazon EBS Snapshots**. Since SQLite is in WAL mode, snapshots are atomic and safe for backups. Schedule them via AWS Backup.
- **Shard Management**: To increase shards, implement a migration tool that rehashes users to new DB files.
- **Concurrency**: The current `ShardWorker` pattern ensures sequential writes per shard, preventing `SQLITE_BUSY` errors while allowing concurrent reads.

## 4. Monitoring & Logging

- **AWS CloudWatch Agent**: Export application logs and system metrics (CPU, Memory, Disk IO).
- **Health Checks**: Configure ALB health checks on `/health` (to be implemented) or root `/`.

## 5. Security Best Practices

1. **At-Rest Encryption**: Enable EBS encryption using AWS KMS.
2. **In-Transit Encryption**: Use AWS Certificate Manager (ACM) with ALB to terminate SSL/TLS.
3. **IAM Least Privilege**: Ensure the EC2 instance can only access its specific S3 buckets or SES identities.
