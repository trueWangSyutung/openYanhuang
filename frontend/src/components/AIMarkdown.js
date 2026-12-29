import React, { useMemo } from 'react';
import DOMPurify from 'dompurify';
import { marked } from 'marked';

export default function AIMarkdown({ content, style }) {
  const html = useMemo(() => {
    if (!content) return '';
    const raw = marked.parse(String(content), { breaks: true, gfm: true });
    return DOMPurify.sanitize(raw, {
      USE_PROFILES: { html: true },
      FORBID_TAGS: ['style', 'iframe', 'form', 'input', 'button', 'script', 'object', 'embed'],
      FORBID_ATTR: ['style', 'onerror', 'onclick', 'onload'],
    });
  }, [content]);

  return (
    <div
      className="ai-markdown"
      style={{ lineHeight: 1.7, ...style }}
      // Hard constraint: AI output is untrusted; only sanitized HTML is rendered.
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
