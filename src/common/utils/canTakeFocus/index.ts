/**
 * Tells whether the focus can move without disturbing anybody: nothing has it, or
 * a button that cannot be pressed, such as one whose action is still under way.
 *
 * @example
 * ```ts
 * if (canTakeFocus()) field.focus()
 * ```
 */
export default function canTakeFocus(): boolean {
  const { activeElement } = document;
  return (
    activeElement === null ||
    activeElement === document.body ||
    (activeElement instanceof HTMLButtonElement && activeElement.disabled)
  );
}
