// Length limits are counted in Unicode code points ("runes"), the same way the
// Go backend counts them (utf8.RuneCountInString) and Postgres does (char_length).
//
// Don't use string.length or the maxLength attribute for these limits: both
// count UTF-16 units, so an emoji like 😀 counts as 2 and the browser would stop
// the user before the server's limit.

/** Number of code points in value: "😀" is 1, where "😀".length is 2. */
export function charCount(value: string): number {
    return [...value].length;
}

/** value cut to at most max code points, without splitting an emoji in half. */
export function clampChars(value: string, max: number): string {
    // Fast path: .length >= the code point count, so short strings are always fine
    if (value.length <= max) return value;
    const chars = [...value];
    return chars.length <= max ? value : chars.slice(0, max).join("");
}
