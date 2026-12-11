/**
 * Edits the same data of several elements as one. A field with different values reads as undefined,
 * and writing a field writes it to every element.
 */

/** The data of several elements read together, where a field with different values is undefined. */
export type Shared<T> = {
  [K in keyof T]: T[K] extends readonly unknown[]
    ? T[K] | undefined
    : T[K] extends object
      ? Shared<T[K]>
      : T[K] | undefined;
};

/**
 * Returns a view on the data of targets that reads a field as the value all targets share and writes it to all.
 * Nested objects become such views as well, arrays count as values. A written object or array is copied per target.
 */
export function sharedData<T extends object>(targets: readonly T[]): Shared<T> {
  // eslint-disable-next-line @typescript-eslint/no-unsafe-type-assertion, @typescript-eslint/consistent-type-assertions -- the proxy answers every field from the targets, so the wrapped object never shows
  return new Proxy({} as Shared<T>, {
    get(_view, key) {
      const values = targets.map((target) => Reflect.get(target, key) as unknown);
      if (values.length > 0 && values.every(isPlainObject)) return sharedData(values);
      const [first] = values;
      return values.every((value) => sameValue(value, first)) ? first : undefined;
    },
    set(_view, key, value: unknown) {
      for (const target of targets) {
        Reflect.set(
          target,
          key,
          typeof value === 'object' && value !== null ? structuredClone(value) : value,
        );
      }
      return true;
    },
    has(_view, key) {
      return targets.some((target) => key in target);
    },
    ownKeys() {
      return [...new Set(targets.flatMap((target) => Reflect.ownKeys(target)))];
    },
    getOwnPropertyDescriptor(_view, key) {
      return {
        configurable: true,
        enumerable: true,
        writable: true,
        value: Reflect.get(targets[0] ?? {}, key) as unknown,
      };
    },
  });
}

/** Reports whether a value is an object with fields, not an array or null. */
function isPlainObject(value: unknown): value is object {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** Reports whether two values are equal, arrays by their items. */
function sameValue(a: unknown, b: unknown): boolean {
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((item, index) => sameValue(item, b[index]));
  }
  return Object.is(a, b);
}
