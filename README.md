# Inchoi Profile

React와 Vite로 만든 국·영문 단일 페이지 프로필입니다. 웹사이트, CV, Portfolio는 [공통 프로필 데이터](profile/profile.json)를 읽습니다.

## 로컬 실행

```sh
npm ci
npm run dev
```

`?lang=ko`와 `?lang=en`으로 첫 화면의 언어를 지정할 수 있습니다. 해시 링크로 프로젝트, 경력, 타임라인에 바로 이동할 수 있습니다.

## 웹과 PDF 4종 생성

Go 1.22+, Node.js 20+, XeLaTeX가 필요합니다. TeX에는 Latin Modern, `fontspec`, `xeCJK`, `geometry`, `enumitem`, `needspace`, `xcolor`, `hyperref`를 설치합니다. 한글 폰트는 Noto Serif CJK KR을 우선 사용하며 macOS에서 AppleMyungjo로 대체할 수 있습니다. `xelatex`를 PATH에서 찾을 수 있어야 합니다.

```sh
npm ci
go run ./cmd/profiledoc
```

Go CLI는 국·영문 CV와 Portfolio를 렌더링해 `public/downloads/`에 기록하고, Vite 사이트를 `dist/`에 빌드합니다. 각 PDF를 임시 디렉터리에서 먼저 렌더링하며, 한 문서라도 렌더링 또는 글꼴 검사에 실패하면 기존 다운로드 세트가 유지됩니다.

임시 경로에 PDF만 생성하려면 다음 명령을 사용합니다.

```sh
go run ./cmd/profiledoc -pdf-only -out /tmp/inchoi-docs
```

프로필 내용은 `profile/profile.json`, 문서 구성과 언어별 제목은 `templates/profiledoc/`, 웹 화면 제목은 `src/i18n.ts`에서 관리합니다. `scripts/build_cv.py`, `scripts/generate_profile_documents.py`, `cv/`는 이전 생성 경로를 확인하기 위한 자료입니다.
