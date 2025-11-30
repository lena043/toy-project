# Genie 빠른 시작 가이드

## 1. 환경 설정

```bash
# 환경 변수 파일 생성
cp .env.example .env

# .env 파일 수정
# SLACK_WEBHOOK_URL을 실제 Slack Webhook URL로 변경
# LOKI_URL을 실제 Loki 서버 주소로 변경
```

## 2. 로컬에서 실행

### 방법 1: Go 직접 실행
```bash
# 의존성 다운로드
make deps

# 빌드 및 실행
make run

# 또는
go run cmd/server/main.go
```

### 방법 2: Docker 사용
```bash
# Docker 이미지 빌드
make docker-build

# Docker 컨테이너 실행
make docker-run
```

## 3. 테스트

```bash
# 서버가 실행 중인 상태에서 다른 터미널에서
make test-webhook

# 또는
./test-webhook.sh
```

## 4. Grafana 설정

### Step 1: Contact Point 생성
1. Grafana UI → **Alerting** → **Contact points**
2. **New contact point** 클릭
3. 설정:
   - Name: `genie-webhook`
   - Integration: **Webhook**
   - URL: `http://genie.default.svc.cluster.local/grafana-webhook`
   - HTTP Method: **POST**

### Step 2: Notification Policy 설정
1. **Notification policies** 탭
2. 원하는 정책에 `genie-webhook`을 Contact point로 지정

### Step 3: Alert Rule 설정
Alert Rule에 다음 Labels를 추가:

```yaml
labels:
  pod: "{{ $labels.pod }}"           # Pod 이름
  namespace: "{{ $labels.namespace }}" # Namespace
  alertname: "PodMemoryHigh"          # Alert 이름
  severity: "warning"                 # 심각도
```

## 5. Kubernetes 배포

```bash
# Secret에 실제 Slack Webhook URL 설정
kubectl create secret generic genie-secret \
  --from-literal=SLACK_WEBHOOK_URL='https://hooks.slack.com/services/YOUR/WEBHOOK/URL'

# ConfigMap 생성
kubectl apply -f k8s-deployment.yaml

# 배포 상태 확인
kubectl get pods -l app=genie
kubectl logs -l app=genie -f
```

## 6. Slack 설정

### Slack Webhook URL 생성
1. https://api.slack.com/apps 접속
2. **Create New App** → **From scratch**
3. App 이름: `Genie Alert Bot`
4. Workspace 선택
5. **Incoming Webhooks** → Activate
6. **Add New Webhook to Workspace**
7. 알림을 받을 채널 선택 (예: #alerts)
8. Webhook URL 복사

### Bot 커스터마이징 (선택사항)
- **Display Information**에서 아이콘, 이름 변경
- **Emoji Icon**: 🧞 `:genie:`

## 7. 로그 확인

```bash
# 로컬 실행 시
# 터미널에 로그가 출력됩니다

# Kubernetes 배포 시
kubectl logs -l app=genie -f

# 특정 Pod
kubectl logs <pod-name> -f
```

## 8. 문제 해결

### Loki 연결 실패
- `LOKI_URL`이 올바른지 확인
- Loki가 실행 중인지 확인
- 네트워크 연결 확인

```bash
# Loki 연결 테스트
curl http://your-loki-url:3100/ready
```

### Slack 메시지 전송 실패
- `SLACK_WEBHOOK_URL`이 올바른지 확인
- Webhook URL이 만료되지 않았는지 확인

```bash
# Slack Webhook 테스트
curl -X POST $SLACK_WEBHOOK_URL \
  -H 'Content-Type: application/json' \
  -d '{"text":"Test message"}'
```

### Pod 로그를 찾을 수 없음
- Grafana Alert의 Labels에 `pod`와 `namespace`가 포함되어 있는지 확인
- Loki에 해당 Pod의 로그가 수집되고 있는지 확인

```bash
# Loki에서 직접 쿼리 테스트
curl -G -s "http://your-loki-url:3100/loki/api/v1/query" \
  --data-urlencode 'query={pod="your-pod-name"}' \
  | jq
```

## 9. 고급 설정

### 로그 분석 패턴 커스터마이징
`internal/analysis/log_analyzer.go` 파일을 수정하여 원하는 패턴을 추가할 수 있습니다.

### Slack 메시지 포맷 변경
`internal/slack/client.go`의 `buildMainMessage` 함수를 수정하여 메시지 포맷을 변경할 수 있습니다.

### 조회 로그 수 조정
`internal/config/config.go`에서 `LogLimit` 값을 변경하거나, 환경 변수로 설정 가능하도록 수정할 수 있습니다.

## 유용한 명령어

```bash
# 전체 명령어 확인
make help

# 코드 포맷팅
make fmt

# 의존성 정리
make deps

# 빌드만 수행
make build

# 정리
make clean
```
