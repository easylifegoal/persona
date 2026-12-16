import { beforeEach, describe, expect, it } from "vitest";
import { formatList, initI18n, t } from "../i18n";
import { watchMatchLine, type ExternalWatchView } from "./watches";

function watch(over: Partial<ExternalWatchView>): ExternalWatchView {
  return {
    id: "watch_example",
    title: "Billing for me",
    source: "lark",
    source_label: "Lark chat",
    on_match: "notify",
    one_shot: false,
    status: "active",
    trigger_count: 0,
    created_at: "2030-01-01T00:00:00Z",
    updated_at: "2030-01-01T00:00:00Z",
    ...over,
  };
}

describe("watchMatchLine", () => {
  beforeEach(async () => {
    await initI18n("en");
  });

  it("shows the hub's mention labels as given", () => {
    const line = watchMatchLine(watch({ keywords: ["billing"], mentions: ["@me", "direct messages"] }));
    expect(line).toBe(
      [
        "Lark chat",
        t("assistant-watches.match_keywords", { value: formatList(["billing"]) }),
        t("assistant-watches.match_mentions", { value: formatList(["@me", "direct messages"]) }),
      ].join(" · "),
    );
    expect(line).not.toContain("@direct messages");
  });
});
