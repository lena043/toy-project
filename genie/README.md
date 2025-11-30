# Genie - Grafana Alert Log Analyzer

Grafana 알람을 받아서 Loki에서 해당 Pod의 로그를 분석하고, 결과를 Slack 스레드로 전송하는 Go 애플리케이션입니다.

## 기능

- 📊 Grafana Webhook 수신
- 🔍 Loki를 통한 Pod 로그 조회
- 🤖 로그 자동 분석 (에러, panic, fatal 감지)
- 💬 Slack 스레드로 분석 결과 전송

## 아키텍처

```
Grafana Alert → Genie Webhook → Loki Query → Log Analysis → Slack Thread
```

## 설치 및 실행

### 1. 환경 변수 설정

```bash
cp .env.example .env
# .env 파일을 수정하여 실제 값을 입력
```

### 2. 빌드 및 실행

```bash
# 빌드
go build -o genie cmd/server/main.go

# 실행
./genie
```

또는 직접 실행:

```bash
go run cmd/server/main.go
```

### 3. Docker로 실행 (선택사항)

```bash
docker build -t genie .
docker run -p 8080:8080 --env-file .env genie
```

## 환경 변수

| 변수명 | 설명 | 기본값 |
|--------|------|--------|
| `PORT` | HTTP 서버 포트 | `8080` |
| `LOKI_URL` | Loki API URL | `http://localhost:3100` |
| `SLACK_WEBHOOK_URL` | Slack Webhook URL | 필수 |
| `SLACK_CHANNEL` | Slack 채널 | `#alerts` |

## Grafana 설정

### Contact Point 설정

1. Grafana → Alerting → Contact points
2. "New contact point" 클릭
3. Integration: **Webhook**
4. URL: `http://your-genie-server:8080/grafana-webhook`
5. HTTP Method: **POST**

### Alert Rule 설정

Alert Rule의 Labels에 다음 정보를 포함해야 합니다:

- `pod`: Pod 이름
- `namespace`: Kubernetes namespace
- `alertname`: 알람 이름
- `severity`: 심각도 (예: critical, warning)

예시:
```yaml
labels:
  pod: my-app-pod-123
  namespace: production
  alertname: HighMemoryUsage
  severity: warning
```

## API 엔드포인트

### Health Check
```bash
GET /health
```

Response:
```json
{
  "status": "healthy"
}
```

### Grafana Webhook
```bash
POST /grafana-webhook
```

Request Body: Grafana Alertmanager webhook payload

## 로그 분석 기능

Genie는 다음 패턴을 감지합니다:

- 🚨 **Panic**: Go panic 발생
- 💀 **Fatal**: 치명적 에러
- ⚠️ **Error**: 일반 에러, exception, failed 등

분석 결과는 다음 정보를 포함합니다:

- 에러 카운트
- 로그 샘플 (최대 5개)
- 권장 조치사항

## 개발

### 프로젝트 구조

```
genie/
├── cmd/
│   └── server/
│       └── main.go           # 서버 엔트리포인트
├── internal/
│   ├── config/
│   │   └── config.go         # 환경 설정
│   ├── grafana/
│   │   └── webhook.go        # Grafana webhook 처리
│   ├── loki/
│   │   └── client.go         # Loki API 클라이언트
│   ├── slack/
│   │   └── client.go         # Slack API 클라이언트
│   └── analysis/
│       └── log_analyzer.go   # 로그 분석 로직
└── go.mod
```

### 테스트

```bash
# 모든 테스트 실행
go test ./...

# 커버리지 포함
go test -cover ./...
```

### Webhook 테스트

```bash
curl -X POST http://localhost:8080/grafana-webhook \
  -H "Content-Type: application/json" \
  -d '{
    "receiver": "webhook",
    "status": "firing",
    "alerts": [{
      "status": "firing",
      "labels": {
        "alertname": "TestAlert",
        "pod": "test-pod",
        "namespace": "default",
        "severity": "warning"
      },
      "annotations": {
        "description": "Test alert for Genie"
      }
    }]
  }'
```

## 라이센스

MIT
