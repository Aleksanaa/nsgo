// The app's TSX tests, against the API that app_test.go answers in the test's process: nsgo test runs them headless, or on a platform with -target.
import { expect, open, test } from "nsgo/test";

test("adds, checks and deletes a to-do", async () => {
  const app = await open("App.tsx");
  await app.waitFor("id:empty", { timeout: 10000 });

  await app.type("id:draft", "Buy milk");
  await app.press("id:add");
  await app.waitFor("id:todo-1", { timeout: 10000 });
  expect(app.texts()).toContain("Buy milk");
  expect(app.value("id:draft")).toBe("");
  expect(app.texts()).toContain("1 left");

  await app.press("id:todo-1");
  await app.waitUntil(() => app.texts().includes("0 left"), { timeout: 10000 });

  await app.press("id:delete-1");
  await app.waitFor("id:todo-1", { timeout: 10000, state: "gone" });
  await app.waitFor("id:empty", { timeout: 10000 });
  expect(app.shows("id:problem")).toBe(false);
});
