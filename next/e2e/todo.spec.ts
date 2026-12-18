import { test, expect } from "@playwright/test";

test.describe("Todo アプリ", () => {
  test("Todo を追加すると一覧に表示される", async ({ page }) => {
    const title = `E2E-${crypto.randomUUID()}`; // テストごとにタイトルは異なるようにする（共通の為）
    await page.goto("/");

    await page.getByLabel("新しいTodo").fill(title); // 入力
    await page.getByRole("button", { name: "追加" }).click(); // クリック
    // title が画面に表示されるか確認
    await expect(page.getByText(title)).toBeVisible();
  });

  test("チェックを付けると、再読み込みしても完了のまま", async ({ page }) => {
    // Todo を追加
    const title = `E2E-${crypto.randomUUID()}`;
    await page.goto("/");
    await page.getByLabel("新しいTodo").fill(title); // 入力
    await page.getByRole("button", { name: "追加" }).click();

    // その Todo のチェックボックスをクリック
    const row = page.getByRole("listitem").filter({ hasText: title }); // その Todo の行
    await row.getByRole("checkbox").click();
    await expect(row.getByRole("checkbox")).toBeChecked();

    await page.reload(); // 再度読み込み
    await expect(row.getByRole("checkbox")).toBeChecked();
  });

  test("削除ボタンを押すと一覧から消える", async ({ page }) => {
    // Todo を追加
    const title = `E2E-${crypto.randomUUID()}`;
    await page.goto("/");
    await page.getByLabel("新しいTodo").fill(title); // 入力
    await page.getByRole("button", { name: "追加" }).click();

    const row = page.getByRole("listitem").filter({ hasText: title });
    await row.getByRole("button", { name: "削除" }).click(); // 削除ボタンクリック

    // 消えたことの確認
    await expect(page.getByText(title)).not.toBeVisible();
  });
});
