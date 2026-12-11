// Pure ArkTS helpers for TextInput MaxLength (UTF-16 code units, matching
// driver.LimitEdit) and PasteBehavior decisions. Kept free of @kit.* imports
// so host tests execute this exact source directly.

export const PASTE_INSERT: number = 0;

export interface ClampedInput {
  text: string;
  caret: number;
}

export interface PasteDecision {
  dispatch: boolean;
  preventDefault: boolean;
}

function isHighSurrogate(code: number): boolean {
  return code >= 0xD800 && code <= 0xDBFF;
}

function isLowSurrogate(code: number): boolean {
  return code >= 0xDC00 && code <= 0xDFFF;
}

// clipUTF16 cuts s to at most maxUnits UTF-16 code units without splitting a
// surrogate pair at the boundary.
export function clipUTF16(s: string, maxUnits: number): string {
  if (maxUnits <= 0) {
    return '';
  }
  if (s.length <= maxUnits) {
    return s;
  }
  let end = maxUnits;
  if (end > 0 && isHighSurrogate(s.charCodeAt(end - 1)) && isLowSurrogate(s.charCodeAt(end))) {
    end--;
  }
  return s.slice(0, end);
}

// canInsertInput reports whether an insertion of insertValue at insertOffset
// into current can insert at least one UTF-16 code unit within maxLength
// (counting a surrogate pair as two units), matching driver.LimitEdit.
// Partial fits return true so onChange can clamp the inserted span cleanly.
export function canInsertInput(
  readonly: boolean,
  current: string,
  selStart: number,
  selEnd: number,
  insertOffset: number,
  insertValue: string,
  maxLength: number
): boolean {
  if (readonly) {
    return false;
  }
  if (maxLength <= 0 || insertValue.length === 0) {
    return true;
  }
  const s0 = Math.max(0, Math.min(selStart, current.length));
  const s1 = Math.max(0, Math.min(selEnd, current.length));
  const lo = Math.min(s0, s1);
  const hi = Math.max(s0, s1);
  const replaced = (hi > lo && insertOffset >= lo && insertOffset <= hi) ? (hi - lo) : 0;
  const room = maxLength - (current.length - replaced);
  if (room <= 0) {
    return false;
  }
  return clipUTF16(insertValue, room).length > 0;
}

// clampInputText enforces maxLength (in UTF-16 code units) on a text change
// from prev to next, matching driver.LimitEdit and Go's clampInputEdit.
// Surrogate pairs are kept intact at prefix, suffix, and truncation boundaries.
export function clampInputText(prev: string, next: string, maxLength: number): ClampedInput {
  if (maxLength <= 0 || next.length <= maxLength) {
    return { text: next, caret: next.length };
  }
  let prefix = 0;
  while (prefix < prev.length && prefix < next.length && prev.charCodeAt(prefix) === next.charCodeAt(prefix)) {
    prefix++;
  }
  if (prefix > 0 && isHighSurrogate(prev.charCodeAt(prefix - 1))) {
    const prevPaired = prefix < prev.length && isLowSurrogate(prev.charCodeAt(prefix));
    const nextPaired = prefix < next.length && isLowSurrogate(next.charCodeAt(prefix));
    if (prevPaired || nextPaired) {
      prefix--;
    }
  }
  let suffix = 0;
  const maxSuffix = Math.min(prev.length - prefix, next.length - prefix);
  while (suffix < maxSuffix &&
    prev.charCodeAt(prev.length - 1 - suffix) === next.charCodeAt(next.length - 1 - suffix)) {
    suffix++;
  }
  if (suffix > 0 && isLowSurrogate(prev.charCodeAt(prev.length - suffix))) {
    const prevStart = prev.length - suffix;
    const nextStart = next.length - suffix;
    const prevPaired = prevStart > prefix && isHighSurrogate(prev.charCodeAt(prevStart - 1));
    const nextPaired = nextStart > prefix && isHighSurrogate(next.charCodeAt(nextStart - 1));
    if (prevPaired || nextPaired) {
      suffix--;
    }
  }
  const replaced = prev.length - prefix - suffix;
  const inserted = next.slice(prefix, next.length - suffix);
  if (inserted.length === 0) {
    return { text: next, caret: prefix };
  }
  const room = maxLength - (prev.length - replaced);
  const kept = room > 0 ? clipUTF16(inserted, room) : '';
  if (kept.length === 0) {
    return { text: prev, caret: prefix };
  }
  return {
    text: prev.slice(0, prefix) + kept + prev.slice(prev.length - suffix),
    caret: prefix + kept.length
  };
}

// decideInputPaste determines whether an ArkUI paste event dispatches
// EventPaste to the engine and whether default ArkUI insertion is prevented.
export function decideInputPaste(disabled: boolean, readonly: boolean, pasteBehavior: number): PasteDecision {
  if (disabled || readonly) {
    return { dispatch: false, preventDefault: true };
  }
  return { dispatch: true, preventDefault: pasteBehavior !== PASTE_INSERT };
}
