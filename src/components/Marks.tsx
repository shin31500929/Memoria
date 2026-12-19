/**
 * 飾りの記号。「✳」「✉」などの文字は iOS などで絵文字（色付き）として表示されるため、SVG で描く。
 * 大きさは周りの font-size（1em）、色は color に合わせる。
 */

/** 8本の線の飾り（✳）。 */
export function AsteriskMark() {
  return (
    <svg className="mark" viewBox="0 0 24 24" width="1em" height="1em" aria-hidden="true" focusable="false">
      <g stroke="currentColor" strokeWidth="1.6" strokeLinecap="round">
        <line x1="12" y1="2.5" x2="12" y2="21.5" />
        <line x1="2.5" y1="12" x2="21.5" y2="12" />
        <line x1="5.3" y1="5.3" x2="18.7" y2="18.7" />
        <line x1="18.7" y1="5.3" x2="5.3" y2="18.7" />
      </g>
    </svg>
  );
}

/** 封筒（✉）。 */
export function EnvelopeMark() {
  return (
    <svg className="mark" viewBox="0 0 24 24" width="1em" height="1em" aria-hidden="true" focusable="false">
      <g fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round">
        <rect x="2.5" y="5.5" width="19" height="13" rx="1" />
        <path d="M2.5 6.5 12 13.5l9.5-7" />
      </g>
    </svg>
  );
}
