import type { Memory } from "../types/memory";

export const memories: Memory[] = [
  {
    id: "memory-001",
    albumId: "album-001",
    sortOrder: 1,
    title: "Our Beginning",
    date: "2026.04",
    description: "すべてはここから始まった。忘れられない最初の一日。",
    photo: "/images/memories/618ab332aba2f7c6de83bdcf66bf31aa.jpg",
    photoCaption: "The beginning of our story.",
  },
  {
    id: "memory-002",
    albumId: "album-001",
    sortOrder: 2,
    title: "Special Days",
    date: "2026.08",
    description: "笑い合った日も、一緒に挑戦した日も。",
    photo: "/images/memories/85674295b56d6a193f86e91a2476cdba.jpg",
    photoCaption: "Moments worth remembering.",
  },
  {
    id: "memory-003",
    albumId: "album-001",
    sortOrder: 3,
    title: "Until We Meet Again",
    date: "2027.03",
    description: "それぞれの道へ進んでも、この時間はずっと変わらない。",
    photo: "/images/memories/bed157248fbe93a059684be33723ea5e.jpg",
    photoCaption: "The memories stay with us.",
  },
];
