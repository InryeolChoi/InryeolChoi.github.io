export type Locale = "ko" | "en";

export const labels = {
  ko: {
    sections: { about: "소개", projects: "프로젝트", career: "경력", timeline: "타임라인", contact: "연락처" },
    kinds: { education: "교육", service: "군 복무", certification: "자격증", learning: "학습", award: "수상·해커톤" },
    nav: "섹션", language: "언어", theme: "테마", system: "시스템", light: "라이트", dark: "다크",
    credentials: "자격증 & 수상 경력", skills: "기술 스택과 관심 분야", details: "활동 내용", skip: "본문으로 이동",
  },
  en: {
    sections: { about: "Summary", projects: "Projects", career: "Career", timeline: "Timeline", contact: "Contact" },
    kinds: { education: "Education", service: "Military service", certification: "Certification", learning: "Training", award: "Award · Hackathon" },
    nav: "Sections", language: "Language", theme: "Theme", system: "System", light: "Light", dark: "Dark",
    credentials: "Certifications & Awards", skills: "Technical skills and interests", details: "Details", skip: "Skip to content",
  },
} as const;
