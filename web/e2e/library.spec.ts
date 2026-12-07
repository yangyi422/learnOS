import { expect, test, type Page } from "@playwright/test";
import type { MediaItem } from "../src/api/media";
import type { ShelfBook } from "../src/api/bookshelf";

// Media fixtures never modify the user's catalog or contact Jellyfin/Calibre.
async function mockMovies(page: Page, count = 6, kind: "movie" | "series" | "book" = "movie") {
  const label = { movie: "电影", series: "电视剧", book: "电子书" }[kind];
  const state = {
    items: Array.from({ length: count }, (_, index): MediaItem => ({
      id: index + 1, Type: kind, Source: kind === "book" ? "calibre" : "jellyfin",
      external_id: kind === "series" ? (index + 1).toString(16).padStart(32, "0") : undefined,
      Title: index === 0 ? `很长的${label}名称：中文与 Unicode 🎬，用于检查选择框和换行` : `合成${label} ${index + 1}`,
      Description: "电影简介，包含空格和中文。这里只是固定的测试数据。",
      Year: 2020 + index, updated_at: "2026-11-18T08:00:00Z",
    })),
    deletes: [] as number[][],
    deleteTypes: [] as string[],
    failDelete: false,
    failList: false,
    delayDelete: 0,
  };
  await page.route("**/api/v1/**", async route => {
    const url = new URL(route.request().url());
    const reply = (data: unknown) => route.fulfill({ json: { data } });
    if (url.pathname === "/api/v1/auth/me") return reply({ id: 1, username: "fixture", role: "admin", status: "active" });
    if (url.pathname === "/api/v1/library/steam-games") return reply({ configured: false, configuration_source: "none", games: [] });
    if (url.pathname === "/api/v1/library/media/batch-delete") {
      const ids = route.request().postDataJSON().ids as number[];
      const type = route.request().postDataJSON().type || "movie";
      state.deletes.push(ids);
      state.deleteTypes.push(type);
      if (state.delayDelete) await new Promise(resolve => setTimeout(resolve, state.delayDelete));
      if (state.failDelete) return route.fulfill({ status: 500, json: { error: { message: "媒体删除失败，请重试。" } } });
      if (ids.some(id => !state.items.some(item => item.id === id && item.Type === type))) {
        return route.fulfill({ status: 404, json: { error: { message: "媒体记录已变化" } } });
      }
      state.items = state.items.filter(item => !ids.includes(item.id));
      return reply({ deleted: ids.length });
    }
    if (url.pathname === "/api/v1/library/media") {
      if (state.failList) return route.fulfill({ status: 500, json: { error: { message: "读取失败" } } });
      const items = state.items.filter(item => item.Type === url.searchParams.get("type") && item.Title.includes(url.searchParams.get("q") || ""));
      const start = (Number(url.searchParams.get("page") || 1) - 1) * 24;
      return reply({ items: items.slice(start, start + 24), total: items.length });
    }
    return reply([]);
  });
  return state;
}

for (const kind of ["series"] as const) {
  const route = "series";
  const label = "电视剧";
  for (const theme of ["light", "dark"] as const) {
    for (const width of [1440, 390]) {
      test(`扩展分类页面外观 ${kind} ${theme} ${width}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 1000 });
        await page.emulateMedia({ reducedMotion: "reduce", colorScheme: theme });
        await page.addInitScript(theme => localStorage.setItem("learnos-theme", theme), theme);
        await page.clock.setFixedTime(new Date("2026-11-18T08:00:00Z"));
        await mockMovies(page, 6, kind);
        await page.goto(`/explore/library/media/${route}`);
        await expect(page.locator(".media-card")).toHaveCount(6);
        await expect(page.getByRole("heading", { name: label, exact: true })).toBeVisible();
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        await page.screenshot({ path: info.outputPath(`${kind}-${theme}-${width}.png`), fullPage: true });
      });
    }
  }
}

const shelfRoute = "/explore/library/media/bookshelf";
const shelfApi = "/api/v1/library/bookshelf";
const sampleBook: ShelfBook = {
  id: 7, title: "城市地图与自然观察：一份用于检查移动端长标题、作者和封面占位的合成书目",
  authors: "合成作者", publisher: "测试出版社", description: "这是一份合成电子书记录。",
  reading_status: "unread", format: "pdf", original_name: "自然观察.pdf", size: 141 * 1024, version: 1,
};

async function mockShelf(page: Page, initial: ShelfBook[] = []) {
  const state = { books: [...initial], trash: [] as ShelfBook[], uploadError: true, listError: false };
  await mockMovies(page, 6, "book");
  await page.route(`**${shelfApi}**`, async route => {
    const req = route.request();
    const url = new URL(req.url());
    const reply = (data: unknown) => route.fulfill({ json: { data } });
    if (req.method() === "GET" && url.pathname === shelfApi) {
      if (state.listError) {
        return route.fulfill({ status: 500, json: { error: { code: "SHELF_ERROR", message: "书库读取失败" } } });
      }
      const status = url.searchParams.get("status");
      const q = url.searchParams.get("q") || "";
      const books = (url.searchParams.get("view") === "trash" ? state.trash : state.books).filter(
        book => (!status || status === book.reading_status) && (book.title.includes(q) || book.authors.includes(q)),
      );
      return reply({ items: books, total: books.length, page_size: 24 });
    }
    if (req.method() === "POST" && url.pathname === shelfApi) {
      expect(req.postData()).toContain("name=\"file\"");
      if (state.uploadError) {
        return route.fulfill({ status: 400, json: { error: { code: "SHELF_FORMAT", message: "请选择有效的 EPUB 或 PDF 文件。" } } });
      }
      state.books = [{ ...sampleBook }];
      return reply(state.books[0]);
    }
    if (req.method() === "PATCH") {
      const book = state.books[0]!;
      expect(req.postDataJSON().version).toBe(book.version);
      state.books[0] = { ...book, ...req.postDataJSON(), version: book.version + 1 };
    }
    if (url.pathname.endsWith("/file")) {
      return route.fulfill({
        body: "%PDF-1.7\n%%EOF\n",
        headers: { "content-type": "application/octet-stream", "content-disposition": 'attachment; filename="fixture.pdf"' },
      });
    }
    if (url.pathname.endsWith("/trash")) state.trash = state.books.splice(0);
    if (url.pathname.endsWith("/restore")) state.books = state.trash.splice(0);
    if (url.pathname.endsWith("/purge")) {
      expect(req.postDataJSON().confirm).toBe(true);
      state.trash = [];
    }
    return reply({ updated: true });
  });
  return state;
}

test("私人书库上传重试、编辑、搜索、下载与回收恢复", async ({ page }) => {
  const state = await mockShelf(page);
  await page.goto("/explore/library/media/books");
  await expect(page.getByRole("heading", { name: "电子书", exact: true })).toBeVisible();
  await expect(page.getByText("书架还没有书籍", { exact: false })).toBeVisible();
  const file = { name: "fixture.pdf", mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.7\n%%EOF\n") };
  await page.locator('input[type="file"]').setInputFiles(file);
  await expect(page.getByRole("alert").filter({ hasText: "请选择有效的 EPUB 或 PDF 文件" })).toBeVisible();
  state.uploadError = false;
  await page.locator('input[type="file"]').setInputFiles(file);
  await page.getByRole("button", { name: /城市地图与自然观察/ }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("书名", { exact: true }).fill("更新后的书名");
  await dialog.getByRole("combobox", { name: "阅读状态" }).press("Enter");
  await page.getByRole("option", { name: "在读", exact: true }).click();
  await dialog.getByRole("button", { name: "保存", exact: true }).click();
  const bookButton = page.getByRole("button", { name: /更新后的书名/ });
  await expect(bookButton).toContainText("在读");
  await page.getByRole("button", { name: "列表", exact: true }).click();
  await expect(page.getByRole("list", { name: "书籍" }).locator(".media-list__row")).toHaveCount(1);
  const status = page.getByRole("combobox", { name: "筛选阅读状态" });
  await status.press("Enter");
  await page.getByRole("option", { name: "已读", exact: true }).click();
  await expect(page.getByText("没有符合条件的书籍")).toBeVisible();
  await status.press("Enter");
  await page.getByRole("option", { name: "全部状态", exact: true }).click();
  const search = page.getByRole("textbox", { name: "搜索书名或作者" });
  await search.fill("不存在");
  await search.press("Enter");
  await expect(page.getByText("没有符合条件的书籍")).toBeVisible();
  await search.fill("合成作者");
  await search.press("Enter");
  await bookButton.click();
  const download = page.waitForEvent("download");
  await dialog.getByRole("link", { name: "下载原文件" }).click();
  expect((await download).suggestedFilename()).toBe("fixture.pdf");
  await dialog.getByRole("button", { name: "移入回收站" }).click();
  await expect(bookButton).toHaveCount(0);
  await page.getByRole("button", { name: "回收站", exact: true }).click();
  await bookButton.click();
  await dialog.getByRole("button", { name: "恢复到书架" }).click();
  await page.getByRole("button", { name: "书架", exact: true }).click();
  await expect(bookButton).toBeVisible();
  await bookButton.click();
  await dialog.getByRole("button", { name: "移入回收站" }).click();
  await page.getByRole("button", { name: "回收站", exact: true }).click();
  await bookButton.click();
  await dialog.getByRole("button", { name: "永久删除", exact: true }).click();
  const confirm = page.getByRole("dialog", { name: "永久删除这本书？" });
  await confirm.getByRole("button", { name: "取消", exact: true }).click();
  await expect(confirm).toBeHidden();
  await dialog.getByRole("button", { name: "永久删除", exact: true }).click();
  await confirm.getByRole("button", { name: "永久删除", exact: true }).click();
  await expect(page.getByText("没有符合条件的书籍")).toBeVisible();
  expect(state.trash).toHaveLength(0);
});

test("私人书库读取失败可重试", async ({ page }) => {
  const state = await mockShelf(page, [sampleBook]);
  state.listError = true;
  await page.goto(shelfRoute);
  await expect(page.getByText("书库读取失败")).toBeVisible();
  state.listError = false;
  await page.getByRole("button", { name: "重试", exact: true }).click();
  await expect(page.getByRole("button", { name: /城市地图与自然观察/ })).toBeVisible();
});

for (const theme of ["light", "dark"] as const) {
  for (const width of [1440, 1024, 390]) {
    test(`私人书库外观 ${theme} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 });
      await page.emulateMedia({ reducedMotion: "reduce", colorScheme: theme });
      await page.addInitScript(value => localStorage.setItem("learnos-theme", value), theme);
      await page.clock.setFixedTime(new Date("2026-11-18T08:00:00Z"));
      await mockShelf(page, [sampleBook, { ...sampleBook, id: 8, title: "合成 EPUB", format: "epub", reading_status: "finished" }]);
      await page.goto(shelfRoute);
      const book = page.getByRole("button", { name: /城市地图与自然观察/ });
      await expect(book).toBeVisible();
      await expect(page.getByRole("list", { name: "书籍" }).locator(".media-card")).toHaveCount(2);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await page.screenshot({ path: info.outputPath("shelf.png"), fullPage: true, animations: "disabled" });
      await book.focus();
      await page.keyboard.press("Enter");
      await expect(page.getByRole("dialog").getByLabel("书名", { exact: true })).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await page.screenshot({ path: info.outputPath("details.png"), animations: "disabled" });
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toBeHidden();
    });
  }
}

async function setMovieCheck(page: Page, name: string | RegExp, checked = true) {
  const input = page.getByRole("checkbox", { name, exact: typeof name === "string" });
  // Element Plus hides its native input (0×0) and exposes a clickable label.
  // Click the actual user target; retain native checked and keyboard assertions.
  if (await input.isChecked() !== checked) await input.locator("xpath=ancestor::label").click();
  await expect(input).toBeChecked({ checked });
}

for (const kind of ["series"] as const) {
  const category = "series";
  const label = "电视剧";
  for (const theme of ["light", "dark"] as const) {
    for (const width of [1440, 390]) {
      test(`扩展分类批量选择 ${kind} ${theme} ${width}`, async ({ page }, info) => {
        await page.setViewportSize({ width, height: 1000 });
        await page.emulateMedia({ reducedMotion: "reduce", colorScheme: theme });
        await page.addInitScript(theme => localStorage.setItem("learnos-theme", theme), theme);
        await page.clock.setFixedTime(new Date("2026-11-18T08:00:00Z"));
        const state = await mockMovies(page, 6, kind);
        await page.goto(`/explore/library/media/${category}`);
        await page.getByRole("button", { name: "批量删除", exact: true }).click();
        const first = page.getByRole("checkbox", { name: `勾选《合成${label} 6》`, exact: true });
        await first.focus();
        await page.keyboard.press("Space");
        await expect(first).toBeChecked();
        await setMovieCheck(page, new RegExp(`勾选《很长的${label}名称`));
        await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toHaveJSProperty("indeterminate", true);
        await page.evaluate(() => window.scrollTo(0, 0));
        expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
        await page.screenshot({ path: info.outputPath(`${kind}-selected-${theme}-${width}.png`), fullPage: true, animations: "disabled" });
        await page.getByRole("button", { name: "删除所选（2）" }).click();
        const confirmation = page.getByRole("dialog", { name: `删除 2 条${label}记录？` });
        await expect(confirmation).toBeVisible();
        // Wait for the teleported overlay's enter transition as well as its
        // child dialog; a visible child can still have a transparent ancestor.
        await expect(page.locator(".el-overlay.is-message-box")).not.toHaveClass(/fade-in-linear-enter/);
        await expect(confirmation).toContainText(kind === "series" ? "同时删除这些电视剧在 LifeOS 中的分集记录" : "不会删除源电子书文件或修改 Calibre 图书库");
        await expect(confirmation).toContainText("下次同步可能重新导入");
        await page.screenshot({ path: info.outputPath(`${kind}-confirm-${theme}-${width}.png`), animations: "disabled" });
        await confirmation.getByRole("button", { name: "取消", exact: true }).click();
        expect(state.deletes).toHaveLength(0);
        await expect(page.getByRole("button", { name: "删除所选（2）" })).toBeEnabled();
      });
    }
  }

  test(`扩展分类删除流程 ${kind} 保留失败选择并清理末页`, async ({ page }) => {
    const state = await mockMovies(page, 25, kind);
    await page.goto(`/explore/library/media/${category}`);
    await page.getByRole("button", { name: "批量删除", exact: true }).click();
    await page.getByRole("button", { name: `选择《合成${label} 24》`, exact: true }).click();
    await expect(page).toHaveURL(new RegExp(`/media/${category}$`));
    await expect(page.locator(".el-dialog")).toHaveCount(0);
    await page.getByRole("button", { name: "列表", exact: true }).click();
    await expect(page.getByRole("checkbox", { name: `勾选《合成${label} 24》`, exact: true })).toBeChecked();
    await setMovieCheck(page, "全选当前页");
    await expect(page.getByRole("button", { name: "删除所选（24）" })).toBeEnabled();
    await page.locator(".el-pager").getByText("2", { exact: true }).click();
    await expect(page.locator(".media-list__row")).toHaveCount(1);
    await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
    await setMovieCheck(page, "全选当前页");
    state.failDelete = true;
    await page.getByRole("button", { name: "删除所选（1）" }).click();
    await page.getByRole("button", { name: "确认删除", exact: true }).click();
    await expect(page.locator(".media-batch").getByRole("alert")).toContainText("媒体删除失败");
    await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toBeChecked();
    state.failDelete = false;
    state.delayDelete = 300;
    await page.getByRole("button", { name: "删除所选（1）" }).click();
    await page.getByRole("button", { name: "确认删除", exact: true }).click();
    await expect(page.getByRole("button", { name: "删除所选（1）" })).toBeDisabled();
    await expect(page.locator(".media-list__row")).toHaveCount(24);
    expect(state.deletes).toEqual([[25], [25]]);
    expect(state.deleteTypes).toEqual([kind, kind]);
    await expect(page.locator(".el-pagination")).toHaveCount(0);
    await setMovieCheck(page, "全选当前页");
    await page.getByRole("textbox", { name: "媒体标题" }).fill("很长");
    await page.getByRole("button", { name: "搜索", exact: true }).click();
    await expect(page.locator(".media-list__row")).toHaveCount(1);
    await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
    await setMovieCheck(page, "全选当前页");
    await page.getByRole("button", { name: "删除所选（1）" }).click();
    await page.getByRole("button", { name: "确认删除", exact: true }).click();
    await expect(page.getByText("暂无媒体", { exact: true })).toBeVisible();
    await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toBeDisabled();
  });
}

test("扩展分类切换清空旧选择，游戏使用独立成就页", async ({ page }) => {
  const state = await mockMovies(page, 6, "movie");
  await page.goto("/explore/library/media/movies");
  await page.getByRole("button", { name: "批量删除", exact: true }).click();
  await setMovieCheck(page, "全选当前页");
  await page.getByRole("link", { name: "返回媒体中心", exact: true }).click();
  await page.locator('a[href="/explore/library/media/series"]').click();
  await expect(page.locator(".media-batch")).toHaveCount(0);
  await expect(page.getByRole("button", { name: "批量删除", exact: true })).toBeDisabled();
  await page.getByRole("link", { name: "返回媒体中心", exact: true }).click();
  await page.locator('a[href="/explore/library/media/games"]').click();
  await expect(page.getByRole("heading", { name: "配置 Steam 同步", exact: true })).toBeVisible();
  await expect(page.getByRole("button", { name: "批量删除", exact: true })).toHaveCount(0);
  expect(state.deletes).toHaveLength(0);
});

for (const theme of ["light", "dark"] as const) {
  for (const width of [1440, 390]) {
    test(`电影页面外观 ${theme} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 });
      await page.emulateMedia({ reducedMotion: "reduce", colorScheme: theme });
      await page.addInitScript(theme => localStorage.setItem("learnos-theme", theme), theme);
      await page.clock.setFixedTime(new Date("2026-11-18T08:00:00Z"));
      await mockMovies(page);
      await page.goto("/explore/library/media/movies");
      await expect(page.locator(".media-card")).toHaveCount(6);
      await expect(page.getByRole("heading", { name: "电影", exact: true })).toBeVisible();
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await page.screenshot({ path: info.outputPath(`movies-${theme}-${width}.png`), fullPage: true });
    });
  }
}

for (const theme of ["light", "dark"] as const) {
  for (const width of [1440, 1024, 390]) {
    test(`电影批量选择外观 ${theme} ${width}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 1000 });
      await page.emulateMedia({ reducedMotion: "reduce", colorScheme: theme });
      await page.addInitScript(theme => localStorage.setItem("learnos-theme", theme), theme);
      await page.clock.setFixedTime(new Date("2026-11-18T08:00:00Z"));
      await mockMovies(page);
      await page.goto("/explore/library/media/movies");
      await page.getByRole("button", { name: "批量删除", exact: true }).click();
      await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
      await setMovieCheck(page, "勾选《合成电影 6》");
      await setMovieCheck(page, /勾选《很长的电影名称/);
      await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toHaveJSProperty("indeterminate", true);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await page.evaluate(() => window.scrollTo(0, 0));
      await page.screenshot({ path: info.outputPath(`movies-selected-${theme}-${width}.png`), fullPage: true });
      await page.getByRole("button", { name: "删除所选（2）" }).click();
      const confirmation = page.getByRole("dialog", { name: "删除 2 条电影记录？" });
      await expect(confirmation).toBeVisible();
      await expect(confirmation).toContainText("不会删除 NAS 文件或 Jellyfin 媒体");
      await expect(confirmation).toContainText("下次同步可能重新导入");
      await page.screenshot({ path: info.outputPath(`movies-confirm-${theme}-${width}.png`) });
      await confirmation.getByRole("button", { name: "取消", exact: true }).click();
      await expect(page.getByRole("button", { name: "删除所选（2）" })).toBeEnabled();
    });
  }
}

test("电影手动勾选、列表共享选择、确认取消、提交防重复与删除后刷新", async ({ page }) => {
  const state = await mockMovies(page);
  await page.goto("/explore/library/media/movies");
  await page.getByRole("button", { name: "批量删除", exact: true }).click();
  await page.getByRole("button", { name: "选择《合成电影 6》", exact: true }).click();
  await expect(page.locator(".el-dialog")).toHaveCount(0);
  await page.getByRole("button", { name: "列表", exact: true }).click();
  await expect(page.getByRole("checkbox", { name: "勾选《合成电影 6》", exact: true })).toBeChecked();
  await setMovieCheck(page, "全选当前页");
  await expect(page.getByRole("button", { name: "删除所选（6）" })).toBeEnabled();
  await page.getByRole("button", { name: "删除所选（6）" }).click();
  await page.getByRole("button", { name: "取消", exact: true }).click();
  expect(state.deletes).toHaveLength(0);
  await expect(page.getByRole("button", { name: "删除所选（6）" })).toBeEnabled();
  await setMovieCheck(page, "全选当前页", false);
  await page.getByRole("checkbox", { name: "勾选《合成电影 6》", exact: true }).focus();
  await page.keyboard.press("Space");
  await expect(page.getByRole("checkbox", { name: "勾选《合成电影 6》", exact: true })).toBeChecked();
  state.delayDelete = 500;
  await page.getByRole("button", { name: "删除所选（1）" }).click();
  await page.getByRole("button", { name: "确认删除", exact: true }).click();
  await expect(page.getByRole("button", { name: "删除所选（1）" })).toBeDisabled();
  await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toBeDisabled();
  await expect(page.locator(".media-list__row")).toHaveCount(5);
  await expect(page.getByText("Jellyfin · 共 5 件", { exact: true })).toBeVisible();
  expect(state.deletes).toEqual([[6]]);
  await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
  await page.getByRole("button", { name: "退出选择", exact: true }).click();
  await page.locator(".media-list__row").first().click();
  await expect(page.locator(".el-dialog")).toBeVisible();
});

test("电影删除失败保留勾选，退出、筛选及分页清空选择，最后一页删除后回退", async ({ page }) => {
  const state = await mockMovies(page, 25);
  await page.goto("/explore/library/media/movies");
  await page.getByRole("button", { name: "批量删除", exact: true }).click();
  await setMovieCheck(page, "全选当前页");
  await expect(page.getByRole("button", { name: "删除所选（24）" })).toBeEnabled();
  await page.locator(".el-pager").getByText("2", { exact: true }).click();
  await expect(page.locator(".media-card")).toHaveCount(1);
  await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
  await setMovieCheck(page, "全选当前页");
  state.failDelete = true;
  await page.getByRole("button", { name: "删除所选（1）" }).click();
  await page.getByRole("button", { name: "确认删除", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("媒体删除失败");
  await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toBeChecked();
  expect(state.items).toHaveLength(25);
  state.failDelete = false;
  await page.getByRole("button", { name: "删除所选（1）" }).click();
  await page.getByRole("button", { name: "确认删除", exact: true }).click();
  await expect(page.locator(".media-card")).toHaveCount(24);
  await expect(page.locator(".el-pagination")).toHaveCount(0);
  await setMovieCheck(page, "全选当前页");
  await page.getByRole("textbox", { name: "媒体标题" }).fill("合成电影 2");
  await page.getByRole("button", { name: "搜索", exact: true }).click();
  await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
  await setMovieCheck(page, "全选当前页");
  await page.getByRole("button", { name: "退出选择", exact: true }).click();
  await page.getByRole("button", { name: "批量删除", exact: true }).click();
  await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
});

test("电影批量删除空态与读取失败不会保留可操作选择", async ({ page }) => {
  const state = await mockMovies(page, 1);
  await page.goto("/explore/library/media/movies");
  await page.getByRole("button", { name: "批量删除", exact: true }).click();
  await setMovieCheck(page, "全选当前页");
  await page.getByRole("button", { name: "删除所选（1）" }).click();
  await page.getByRole("button", { name: "确认删除", exact: true }).click();
  await expect(page.getByText("暂无媒体", { exact: true })).toBeVisible();
  await expect(page.getByRole("checkbox", { name: "全选当前页", exact: true })).toBeDisabled();
  state.failList = true;
  await page.getByRole("button", { name: "搜索", exact: true }).click();
  await expect(page.locator(".media-results").getByRole("alert")).toContainText("媒体读取失败");
  await expect(page.getByRole("button", { name: "删除所选（0）" })).toBeDisabled();
});

// 资料库首页只保留工具与媒体中心入口；专题与页面阅读器已下线。
test("资料库首页提供挖角手帐工具入口", async ({ page }) => {
  await page.route("**/api/v1/**", route => {
    const path = new URL(route.request().url()).pathname;
    if (path === "/api/v1/auth/me")
      return route.fulfill({ json: { data: { id: 1, username: "fixture", role: "admin", status: "active" } } });
    return route.fulfill({ json: { data: [] } });
  });
  await page.goto("/explore/library");
  await expect(
    page.getByRole("heading", { name: "工具", exact: true }),
  ).toBeVisible();
  const link = page.getByRole("link", { name: /万缕千丝 · 挖角手帐/ });
  await expect(link).toBeVisible();
  await expect(link).toHaveAttribute(
    "href",
    "/library-tools/fefw-planner/planner.html?from=library",
  );
  await expect(link).toHaveAttribute("target", "_blank");
});
