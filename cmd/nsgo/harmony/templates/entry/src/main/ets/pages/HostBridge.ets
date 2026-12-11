// Pure ArkTS helpers for Bridge.measure and coalesced ArkWeb runJavaScript
// input dispatch. Kept free of @kit.* and @ohos.* imports so host tests
// execute this exact source directly.

export interface MeasureTextRequest {
  textContent: string;
  fontSize: number;
  fontWeight: number;
  italic: boolean;
  fontFamily?: string;
  constraintWidth?: number;
}

export interface MeasureTextSize {
  width: number;
  height: number;
}

// measureTextJSON measures text via measureFn (returning pixel dimensions,
// matching @ohos.measure's MeasureText.measureTextSize) and formats "[w,h]"
// in vp. It forwards fontFamily when non-empty and measures unwrapped first so
// text that already fits within width (including explicit newlines) avoids a
// redundant second measureTextSize call.
export function measureTextJSON(
  text: string,
  size: number,
  weight: number,
  italic: boolean,
  family: string,
  width: number,
  pxToVp: (px: number) => number,
  measureFn: (opts: MeasureTextRequest) => MeasureTextSize
): string {
  const opts: MeasureTextRequest = {
    textContent: text,
    fontSize: size,
    fontWeight: weight,
    italic: italic
  };
  if (family !== '') {
    opts.fontFamily = family;
  }
  const own = measureFn(opts);
  const ownPxW = Number(own.width);
  const ownVpW = pxToVp(ownPxW);
  if (width <= 0 || ownVpW <= width) {
    return '[' + ownVpW + ',' + pxToVp(Number(own.height)) + ']';
  }
  const wrapped: MeasureTextRequest = {
    textContent: text,
    fontSize: size,
    fontWeight: weight,
    italic: italic,
    constraintWidth: width
  };
  if (family !== '') {
    wrapped.fontFamily = family;
  }
  const sw = measureFn(wrapped);
  const w = Math.min(Number(sw.width), ownPxW);
  return '[' + pxToVp(w) + ',' + pxToVp(Number(sw.height)) + ']';
}

interface DispatchEntry {
  key: string;
  script: string;
}

// CoalescingDispatcher serializes ArkWeb runJavaScript evaluations so at most
// one input/event script is in flight at a time. Coalescable continuous streams
// (TouchMove, per-view scroll, per-view zoom) overwrite their pending entry in
// place while discrete events (Down/Up/Cancel, scroll phase transitions, taps,
// keys, replies) stay lossless and freeze earlier coalescable entries so causal
// order is preserved.
export class CoalescingDispatcher {
  private readonly run: (script: string) => Promise<string>;
  private queue: DispatchEntry[] = [];
  private active: Map<string, DispatchEntry> = new Map<string, DispatchEntry>();
  private inFlight: boolean = false;

  constructor(run: (script: string) => Promise<string>) {
    this.run = run;
  }

  enqueue(script: string): void {
    this.active.clear();
    this.queue.push({ key: '', script: script });
    this.drain();
  }

  enqueueCoalesced(key: string, script: string): void {
    const existing = this.active.get(key);
    if (existing !== undefined) {
      existing.script = script;
      return;
    }
    const entry: DispatchEntry = { key: key, script: script };
    this.active.set(key, entry);
    this.queue.push(entry);
    this.drain();
  }

  pendingCount(): number {
    return this.queue.length;
  }

  isInFlight(): boolean {
    return this.inFlight;
  }

  private drain(): void {
    while (!this.inFlight && this.queue.length > 0) {
      const entry = this.queue.shift();
      if (entry === undefined) {
        return;
      }
      if (entry.key !== '' && this.active.get(entry.key) === entry) {
        this.active.delete(entry.key);
      }
      this.inFlight = true;
      let settled = false;
      const finish = (): void => {
        if (settled) {
          return;
        }
        settled = true;
        this.inFlight = false;
        this.drain();
      };
      try {
        this.run(entry.script).then(finish).catch(finish);
      } catch (_e) {
        settled = true;
        this.inFlight = false;
      }
    }
  }
}
