# KRX Stock Info Service

KRX(한국거래소) 상장 정보를 조회하는 Go 웹 서비스입니다.

## 기능

- 상장 기업명으로 주식 정보 검색
- 종목코드, 종목명, ISIN코드, 시장구분 제공

## 환경 변수

- `DATA_GO_KR_API_KEY`: Data.go.kr API 키 (필수)

### .env 파일 사용

프로젝트 루트에 `.env` 파일을 생성하여 환경변수를 설정할 수 있습니다:

```bash
# .env 파일 생성
echo "DATA_GO_KR_API_KEY=your_api_key_here" > .env
```

또는 텍스트 에디터로 `.env` 파일을 직접 생성:

```env
# Data.go.kr API 키
DATA_GO_KR_API_KEY=your_api_key_here
```

**주의**: `.env` 파일은 `.gitignore`에 포함되어 있어 Git에 커밋되지 않습니다.

## Docker 사용법

### 이미지 빌드

```bash
docker build -t krx-stock-info .
```

### 컨테이너 실행

```bash
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/.env:/app/.env \
  --name krx-stock-info \
  krx-stock-info
```

### Docker Compose 사용

`docker-compose.yml` 파일을 생성하여 사용할 수 있습니다:

```yaml
version: '3.8'
services:
  krx-stock-info:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./.env:/app/.env
    restart: unless-stopped
```

## API 사용법

### 주식 검색

```
GET /search?key=삼성전자
```

**응답 예시:**
```json
[
  {
    "ticker": "005930",
    "name": "삼성전자",
    "isin": "KR7005930003",
    "market": "KOSPI"
  }
]
```