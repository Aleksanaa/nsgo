// The app's TSX tests, against the API that app_test.go answers in the test's process: nsgo test runs them headless, or on a platform with -target.
import { expect, open, test } from "nsgo/test";

test("adds and deletes a note", async () => {
  const app = await open("App.tsx");
  await app.type("id:draft", "Buy milk");
  await app.press("id:add");
  await app.waitFor("id:note-1", { timeout: 10000 });
  expect(app.texts()).toContain("Buy milk");
  expect(app.value("id:draft")).toBe("");

  await app.press("id:delete-1");
  await app.waitFor("id:note-1", { timeout: 10000, state: "gone" });
  expect(app.shows("id:problem")).toBe(false);
});
