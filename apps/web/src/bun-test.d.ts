declare module "bun:test" {
  type Run = () => void | Promise<void>;

  export function describe(name: string, run: () => void): void;
  export const test: {
    (name: string, run: Run): void;
    each<C extends readonly unknown[]>(
      cases: readonly C[],
    ): (name: string, run: (...args: [...C]) => void | Promise<void>) => void;
    each<C extends object>(cases: readonly C[]): (name: string, run: (c: C) => void | Promise<void>) => void;
  };
  export function afterEach(run: Run): void;
  export function expect<T>(value: T): {
    toBe(expected: T): void;
    toEqual(expected: unknown): void;
    toBeNull(): void;
    toBeUndefined(): void;
    toHaveLength(length: number): void;
    toThrow(expected?: unknown): void;
    toContain(expected: string): void;
    toStartWith(expected: string): void;
  };
  export const jest: {
    useFakeTimers(): void;
    useRealTimers(): void;
    advanceTimersByTime(ms: number): void;
  };
}
