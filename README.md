# Inchoi Profile

React와 Vite로 만든 국·영문 단일 페이지 프로필입니다. 웹사이트와 PDF는 [공통 프로필 데이터](profile/profile.json)를 읽습니다.

## 로컬 실행

```sh
npm ci
npm run dev
```

`?lang=ko`와 `?lang=en`으로 첫 화면의 언어를 지정할 수 있습니다. 해시 링크로 프로젝트, 경력, 타임라인에 바로 이동할 수 있습니다.

## 웹 빌드

```sh
npm run build
```

`main`에 병합하면 GitHub Actions가 빌드해 GitHub Pages에 배포합니다.

## CV와 Portfolio PDF 생성

공개 다운로드 4종은 Go 1.22+와 Chromium(또는 Chrome)으로 생성합니다. Noto Sans KR과 Inter의 정적 TTF(400, 600, 700)를 한 디렉터리에 준비합니다. 파일명은 `NotoSansKR-400.ttf`, `Inter-400.ttf` 형식입니다.

```sh
go run ./cmd/profiledoc \
  -editorial-out /tmp/inchoi-editorial-pdfs \
  -preview-fonts /path/to/static-fonts \
  -chrome /path/to/chromium
```

생성된 PDF를 확인한 뒤 같은 이름으로 `public/downloads/`에 복사합니다. 국문 첫 페이지만 확인하려면 `-editorial-out` 대신 `-preview-out`을 사용합니다.

`-editorial-out`이나 `-preview-out` 없이 실행하면 이전 XeLaTeX 디자인으로 `public/downloads/`를 덮어씁니다. 이전 경로를 확인할 때는 `-pdf-only -out <임시 경로>`를 함께 지정합니다.

## 콘텐츠 위치

- `profile/profile.json`: 웹 전체 문구, PDF의 소개와 기술 스택
- `profile/document-draft.json`: PDF의 프로젝트, 경력, 학력·자격
- `templates/profiledoc/editorial-preview/`: PDF 레이아웃
- `src/i18n.ts`: 웹 화면 제목

`scripts/build_cv.py`, `scripts/generate_profile_documents.py`, `cv/`는 이전 생성 경로를 확인하기 위한 자료입니다.
