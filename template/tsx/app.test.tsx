// The app's TSX tests: nsgo test runs them headless, or on a platform
// with -target.
import { expect, open, test } from "nsgo/test";

test("counts presses", async () => {
  const app = await open("App.tsx");
  const before = app.value("id:presses");
  await app.press("role:button[Press me]");
  expect(app.value("id:presses")).not.toBe(before);
});
