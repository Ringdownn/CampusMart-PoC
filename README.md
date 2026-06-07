# CampusMart-PoC Local Deployment Guide

This guide shows how to run the backend locally with Docker Compose for Android testing.

## 1. Requirements

Install these tools first:

- Git
- Docker
- Docker Compose


## 2. Clone The Code

```bash
git clone git@github.com:Ringdownn/CampusMart-PoC.git
cd CampusMart-PoC
```

## 3. Configure `.env`

```bash
cd deploy/docker
cp .env.example .env
```

For local testing, check these values first:

```env
MYSQL_ROOT_PASSWORD=root
MYSQL_DATABASE=campusmart
RABBITMQ_USER=campusmart
RABBITMQ_PASSWORD=campusmart
MINIO_ACCESS_KEY=campusmart
MINIO_SECRET_KEY=campusmart
MINIO_BUCKET=campusmart
JWT_SECRET=change-me-at-least-32-bytes-random-secret
GATEWAY_PORT=8080
APP_PUBLIC_BASE_URL=http://your-lan-ip:8080
```

If you only test normal browsing, goods, and chat, you can leave Alipay and Alibaba Cloud empty:

```env
ALIPAY_APP_ID=
ALIPAY_APP_PRIVATE_KEY=
ALIPAY_PUBLIC_KEY=
ALIPAY_IS_PRODUCTION=false
ALIBABA_CLOUD_ACCESS_KEY_ID=
ALIBABA_CLOUD_ACCESS_KEY_SECRET=
```

To test Alipay sandbox payment, fill these values:

```env
ALIPAY_APP_ID=your-sandbox-app-id
ALIPAY_NOTIFY_URL=http://your-lan-ip:8080/app/payments/alipay/notify
ALIPAY_APP_PRIVATE_KEY=your-app-private-key
ALIPAY_PUBLIC_KEY=alipay-public-key
ALIPAY_IS_PRODUCTION=false
```

To test SMS code or search translation, fill these values:

```env
ALIBABA_CLOUD_ACCESS_KEY_ID=your-access-key-id
ALIBABA_CLOUD_ACCESS_KEY_SECRET=your-access-key-secret
ALIYUN_SMS_SIGN_NAME=your-sms-sign-name
ALIYUN_SMS_TEMPLATE_CODE=your-sms-template-code
```

## 4. Start Backend Services

Run this in `deploy/docker`:

```bash
docker-compose up -d --build
```

If you use Docker Compose v2:

```bash
docker compose up -d --build
```

Check containers:

```bash
docker-compose ps
```

Check gateway health:

```bash
curl http://127.0.0.1:8080/actuator/health
```

Expected result:

```json
{"status":"UP"}
```

## 5. Configure Android Client

Edit this file:

```text
Android/app/src/main/res/values/config.xml
```

If you use an Android emulator:

```xml
<string name="base_url" translatable="false">http://10.0.2.2:8080</string>
```

If you use a real phone on the same LAN:

```xml
<string name="base_url" translatable="false">http://your-lan-ip:8080</string>
```

Then run the app in Android Studio.

## 6. AI Tagging

The PoC repo supports AI image tagging, but it does not include the CLIP model weight file.

Docker build will not download the model automatically. Download it before starting the service:

```bash
cd server/ai-tagging
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
python scripts/download_model.py
```

The model files should be saved here:

```text
server/ai-tagging/data/models/clip-vit-base-patch32/
```

At least this file should exist:

```text
pytorch_model.bin
```

Then start services:

```bash
cd ../../deploy/docker
docker-compose up -d --build
```

Check AI service status:

```bash
docker exec campusmart-ai-tagging python -c "import urllib.request; print(urllib.request.urlopen('http://127.0.0.1:8080/health').read().decode())"
```

If the model download fails, `ai-tagging` can still run in fallback mode. In fallback mode, the service starts normally, but image tags are simple fallback tags instead of real CLIP results.
