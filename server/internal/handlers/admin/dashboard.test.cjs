const test = require("node:test");
const assert = require("node:assert/strict");

const {
  formatNumber,
  formatPercent,
  formatDuration,
  formatChange,
  athensToday,
  validDate,
  buildQuery,
  safeArticleURL,
  heatLevel,
  peakIndex,
  chartLabel,
  chartScale,
  formatRange,
  createCell
} = require("./dashboard.js");

const TODAY = "2026-12-08";

/* =========================================
   DATE FILTERS
========================================= */

test("default monthly query", () => {

  assert.equal(
    buildQuery({
      period: "month"
    }, TODAY),

    "period=month"
  );
});

test("historical daily query", () => {

  assert.equal(
    buildQuery({
      period: "day",
      date: "2026-12-01"
    }, TODAY),

    "period=day&date=2026-12-01"
  );
});

test("historical monthly and yearly queries", () => {

  assert.equal(
    buildQuery({
      period: "month",
      date: "2026-11-15"
    }, TODAY),

    "period=month&date=2026-11-15"
  );

  assert.equal(
    buildQuery({
      period: "year",
      date: "2025-01-01"
    }, TODAY),

    "period=year&date=2025-01-01"
  );
});

test("all-time query ignores inactive date fields", () => {

  assert.equal(
    buildQuery({
      period: "all",
      date: "invalid",
      from: "invalid",
      to: "invalid"
    }, TODAY),

    "period=all"
  );
});

test("monthly query ignores inactive custom fields", () => {

  assert.equal(
    buildQuery({
      period: "month",
      from: "invalid",
      to: "invalid"
    }, TODAY),

    "period=month"
  );
});

test("custom query includes both dates", () => {

  assert.equal(
    buildQuery({
      period: "custom",
      from: "2026-12-01",
      to: "2026-12-08"
    }, TODAY),

    "period=custom&from=2026-12-01&to=2026-12-08"
  );
});

test("single-day custom range is allowed", () => {

  assert.equal(
    buildQuery({
      period: "custom",
      from: TODAY,
      to: TODAY
    }, TODAY),

    "period=custom&from=2026-12-08&to=2026-12-08"
  );
});

test("invalid period is rejected", () => {

  assert.throws(() => {

    buildQuery({
      period: "invalid"
    }, TODAY);

  }, /Invalid statistics period/);
});

test("invalid calendar dates are rejected", () => {

  assert.equal(validDate("2026-02-30"), false);
  assert.equal(validDate("2026-02-29"), false);

  assert.equal(validDate("2024-02-29"), true);

  assert.equal(validDate("2026-13-01"), false);
  assert.equal(validDate("2026-00-01"), false);
  assert.equal(validDate("2026-12-00"), false);

  assert.equal(validDate("0000-01-01"), false);
  assert.equal(validDate("invalid"), false);
  assert.equal(validDate(""), false);

  assert.equal(validDate("2026-12-08"), true);
});

test("future dates are rejected", () => {

  assert.throws(() => {

    buildQuery({
      period: "day",
      date: "2026-12-09"
    }, TODAY);

  }, /Invalid reference date/);

  assert.throws(() => {

    buildQuery({
      period: "custom",
      from: "2026-12-01",
      to: "2026-12-09"
    }, TODAY);

  }, /future/);
});

test("reversed custom range is rejected", () => {

  assert.throws(() => {

    buildQuery({
      period: "custom",
      from: "2026-12-08",
      to: "2026-12-01"
    }, TODAY);

  }, /start date/);
});

test("custom ranges require both dates", () => {

  assert.throws(() => {

    buildQuery({
      period: "custom",
      from: "2026-12-01"
    }, TODAY);

  }, /both custom dates/);
});

test("366-day custom range is allowed", () => {

  assert.equal(
    buildQuery({
      period: "custom",
      from: "2024-01-01",
      to: "2024-12-31"
    }, TODAY),

    "period=custom&from=2024-01-01&to=2024-12-31"
  );
});

test("custom range above 366 days is rejected", () => {

  assert.throws(() => {

    buildQuery({
      period: "custom",
      from: "2024-01-01",
      to: "2025-01-01"
    }, TODAY);

  }, /366 days/);
});

/* =========================================
   TIMEZONE
========================================= */

test("Athens winter date respects local midnight", () => {

  const now = new Date(
    "2026-12-08T22:30:00Z"
  );

  assert.equal(
    athensToday(now),
    "2026-12-09"
  );
});

test("Athens summer date respects daylight saving", () => {

  const now = new Date(
    "2026-07-01T21:30:00Z"
  );

  assert.equal(
    athensToday(now),
    "2026-07-02"
  );
});

test("range formatting respects exclusive end", () => {

  const formatted = formatRange({
    start: "2026-12-01T00:00:00+02:00",
    end: "2026-12-02T00:00:00+02:00"
  });

  assert.match(formatted, /1 Dec 2026/);
  assert.match(formatted, /23:59/);

  assert.doesNotMatch(
    formatted,
    /2 Dec 2026/
  );
});

/* =========================================
   METRIC FORMATTING
========================================= */

test("numeric formatting", () => {

  assert.equal(
    formatNumber(123456),
    "123,456"
  );

  assert.equal(formatNumber(undefined), "0");
  assert.equal(formatNumber(null), "0");
  assert.equal(formatNumber(NaN), "0");
  assert.equal(formatNumber(-1), "0");
});

test("percentage formatting", () => {

  assert.equal(formatPercent(24.567), "24.6%");
  assert.equal(formatPercent(0), "0.0%");
});

test("session duration formatting", () => {

  assert.equal(formatDuration(0), "0s");
  assert.equal(formatDuration(45), "45s");

  assert.equal(
    formatDuration(125),
    "2m 5s"
  );

  assert.equal(
    formatDuration(3720),
    "1h 2m"
  );

  assert.equal(formatDuration(-1), "0s");
});

test("positive comparison formatting", () => {

  assert.deepEqual(
    formatChange(25),

    {
      text: "+25.0% vs previous period",
      className: "positive"
    }
  );
});

test("negative comparison formatting", () => {

  assert.deepEqual(
    formatChange(-50),

    {
      text: "-50.0% vs previous period",
      className: "negative"
    }
  );
});

test("undefined growth baseline", () => {

  assert.deepEqual(
    formatChange(null),

    {
      text: "No comparison baseline",
      className: ""
    }
  );
});

test("unchanged comparison", () => {

  assert.deepEqual(
    formatChange(0),

    {
      text: "0.0% vs previous period",
      className: ""
    }
  );
});

/* =========================================
   CHARTS
========================================= */

test("chart scale handles an empty period", () => {

  assert.equal(
    chartScale([]),
    4
  );

  assert.equal(
    chartScale([
      {
        page_views: 0,
        link_clicks: 0
      }
    ]),
    4
  );
});

test("chart scale includes both data series", () => {

  assert.equal(
    chartScale([
      {
        page_views: 10,
        link_clicks: 17
      }
    ]),

    20
  );
});

test("daily chart labels preserve timezone offsets", () => {

  const first = chartLabel(
    "2026-10-25T03:00:00+03:00",
    "hour"
  );

  const second = chartLabel(
    "2026-10-25T03:00:00+02:00",
    "hour"
  );

  assert.equal(first, "03:00 +03:00");
  assert.equal(second, "03:00 +02:00");

  assert.notEqual(first, second);
});

test("monthly chart uses compact date labels", () => {

  assert.equal(
    chartLabel("2026-12-08", "day"),
    "12-08"
  );

  assert.equal(
    chartLabel("2026-12", "month"),
    "2026-12"
  );

  assert.equal(
    chartLabel("2026", "year"),
    "2026"
  );
});

test("heatmap intensity handles empty data", () => {

  assert.equal(heatLevel(0, 0), 0);
  assert.equal(heatLevel(0, 100), 0);
});

test("heatmap intensity is bounded", () => {

  assert.equal(heatLevel(1, 100), 1);
  assert.equal(heatLevel(20, 100), 1);
  assert.equal(heatLevel(50, 100), 3);
  assert.equal(heatLevel(100, 100), 5);

  assert.equal(heatLevel(200, 100), 5);
});

test("peak detection handles empty traffic", () => {

  assert.equal(peakIndex([]), -1);

  assert.equal(
    peakIndex([0, 0, 0]),
    -1
  );
});

test("peak detection identifies highest traffic", () => {

  assert.equal(
    peakIndex([12, 4, 27, 8]),
    2
  );
});

test("peak detection resolves ties consistently", () => {

  assert.equal(
    peakIndex([12, 27, 27, 8]),
    1
  );
});

/* =========================================
   SECURITY
========================================= */

test("valid article URLs are allowed", () => {

  assert.equal(
    safeArticleURL(
      "https://example.com/article"
    ),

    "https://example.com/article"
  );

  assert.equal(
    safeArticleURL(
      "http://example.com/article"
    ),

    "http://example.com/article"
  );
});

test("unsafe article URLs are rejected", () => {

  const urls = [
    "javascript:alert(1)",
    "data:text/html,<script>alert(1)</script>",
    "file:///etc/passwd",
    "ftp://example.com/file",
    "//example.com/article",
    "/relative/article",
    "https://user:password@example.com/",
    "https://example.com/\narticle",
    "invalid",
    "",
    null
  ];

  for (const url of urls) {

    assert.equal(
      safeArticleURL(url),
      null,
      `Expected rejection: ${url}`
    );
  }
});

test("database text is not interpreted as HTML", () => {

  const doc = {
    createElement(tag) {

      assert.equal(tag, "td");

      return {
        textContent: "",
        className: "",

        set innerHTML(value) {
          throw new Error(
            "Unsafe HTML rendering attempted"
          );
        }
      };
    }
  };

  const payload =
    `<img src=x onerror="alert(1)">`;

  const cell = createCell(
    doc,
    payload
  );

  assert.equal(
    cell.textContent,
    payload
  );
});

test("numeric table cells receive numeric class", () => {

  const doc = {
    createElement() {
      return {
        className: "",
        textContent: ""
      };
    }
  };

  const cell = createCell(
    doc,
    123,
    true
  );

  assert.equal(cell.className, "numeric");
  assert.equal(cell.textContent, "123");
});