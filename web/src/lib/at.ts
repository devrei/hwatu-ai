/**
 * items[i], for an index the caller knows is in range (the frame of the
 * current step, the decision before it). A wrong index throws here, with
 * the numbers, instead of passing undefined on to fail somewhere else.
 */
export function at<T>(items: readonly T[], i: number): T {
  const item = items[i];
  if (item === undefined) throw new RangeError(`index ${i} is outside 0..${items.length - 1}`);
  return item;
}
