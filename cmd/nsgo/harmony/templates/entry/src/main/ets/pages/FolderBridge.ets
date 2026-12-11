// Pure ArkTS helpers for picked-folder bridge envelopes and read-size bounds.
// Kept free of @kit.* imports so host tests execute this exact source directly.

// MAX_FOLDER_READ_BYTES caps a single synchronous picked-folder read over the
// JavaScriptProxy bridge so allocating an ArrayBuffer plus its base64 copy
// cannot exhaust memory or fail silently.
export const MAX_FOLDER_READ_BYTES: number = 16 * 1024 * 1024;

// OpenHarmony @ohos.file.fs error codes used by host-side validation.
export const OHOS_EISDIR: number = 13900019;
export const OHOS_EINVAL: number = 13900020;
export const OHOS_EFBIG: number = 13900024;

// FolderItem is one entry the host lists in a folder the user picked.
export interface FolderItem {
  n: string;
  d: boolean;
  s: number;
}

// FolderListReply is the success JSON envelope returned by Bridge.listdir.
export interface FolderListReply {
  ok: boolean;
  entries: FolderItem[];
}

// FolderDataReply is the success JSON envelope returned by Bridge.readfile.
export interface FolderDataReply {
  ok: boolean;
  data: string;
}

// FolderErrorReply is the error JSON envelope returned by Bridge.listdir and
// Bridge.readfile.
export interface FolderErrorReply {
  ok: boolean;
  err: string;
  code: number;
}

export function folderListOk(entries: FolderItem[]): string {
  const reply: FolderListReply = { ok: true, entries: entries };
  return JSON.stringify(reply);
}

export function folderDataOk(data: string): string {
  const reply: FolderDataReply = { ok: true, data: data };
  return JSON.stringify(reply);
}

export function folderError(err: string, code: number): string {
  const safeCode: number = Number.isFinite(code) ? Math.trunc(code) : 0;
  const msg: string = err !== '' ? err : 'harmonyos folder error';
  const reply: FolderErrorReply = { ok: false, err: msg, code: safeCode };
  return JSON.stringify(reply);
}

// checkFolderReadSize validates a file's reported byte length before allocating
// an ArrayBuffer. Returns an empty string when readable, or a JSON error
// envelope when negative, non-finite, or above maxBytes.
export function checkFolderReadSize(size: number, maxBytes: number = MAX_FOLDER_READ_BYTES): string {
  if (!Number.isFinite(size) || size < 0) {
    return folderError('invalid file size: ' + size, OHOS_EINVAL);
  }
  if (size > maxBytes) {
    return folderError('file too large: ' + size + ' bytes exceeds ' + maxBytes + ' byte limit', OHOS_EFBIG);
  }
  return '';
}
