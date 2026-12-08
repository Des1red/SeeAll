"use strict";

const TIMEZONE = "Europe/Athens";
const REFRESH_INTERVAL = 30000;

const DAYS = [
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
  "Sunday"
];

const PERIODS = [
  "day",
  "month",
  "year",
  "all",
  "custom"
];

const numberFormat = new Intl.NumberFormat("en-US");

const dateFormat = new Intl.DateTimeFormat("en-GB", {
  timeZone: TIMEZONE,
  dateStyle: "medium",
  timeStyle: "short"
});

function count(value) {
  const number = Number(value);

  return Number.isFinite(number) && number >= 0
    ? number
    : 0;
}

function formatNumber(value) {
  return numberFormat.format(count(value));
}

function formatPercent(value) {
  return count(value).toFixed(1) + "%";
}

function formatDuration(value) {
  const seconds = Math.round(count(value));

  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remaining = seconds % 60;

  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }

  if (minutes > 0) {
    return `${minutes}m ${remaining}s`;
  }

  return `${remaining}s`;
}

function formatChange(value) {
  if (
    value === null ||
    value === undefined ||
    !Number.isFinite(value)
  ) {
    return {
      text: "No comparison baseline",
      className: ""
    };
  }

  return {
    text:
      (value > 0 ? "+" : "") +
      value.toFixed(1) +
      "% vs previous period",

    className:
      value > 0
        ? "positive"
        : value < 0
          ? "negative"
          : ""
  };
}

function athensToday(now = new Date()) {
  const parts = new Intl.DateTimeFormat("en-CA", {
    timeZone: TIMEZONE,
    year: "numeric",
    month: "2-digit",
    day: "2-digit"
  }).formatToParts(now);

  const get = type =>
    parts.find(part => part.type === type).value;

  return `${get("year")}-${get("month")}-${get("day")}`;
}

function validDate(value) {
  if (
    typeof value !== "string" ||
    !/^\d{4}-\d{2}-\d{2}$/.test(value) ||
    value.startsWith("0000")
  ) {
    return false;
  }

  const date = new Date(value + "T00:00:00Z");

  return Number.isFinite(date.getTime()) &&
    date.toISOString().slice(0, 10) === value;
}

function buildQuery({
  period,
  date = "",
  from = "",
  to = ""
}, today = athensToday()) {

  if (!PERIODS.includes(period)) {
    throw new Error("Invalid statistics period.");
  }

  const params = new URLSearchParams({
    period
  });

  if (period === "custom") {
    if (!validDate(from) || !validDate(to)) {
      throw new Error("Select both custom dates.");
    }

    if (from > to) {
      throw new Error("The start date must precede the end date.");
    }

    if (to > today) {
      throw new Error("The end date cannot be in the future.");
    }

    const days =
      (Date.parse(to) - Date.parse(from)) / 86400000 + 1;

    if (days > 366) {
      throw new Error("Custom ranges cannot exceed 366 days.");
    }

    params.set("from", from);
    params.set("to", to);

  } else if (period !== "all" && date !== "") {

    if (!validDate(date) || date > today) {
      throw new Error("Invalid reference date.");
    }

    params.set("date", date);
  }

  return params.toString();
}

function safeArticleURL(value) {
  if (
    typeof value !== "string" ||
    /[\u0000-\u001f\u007f]/.test(value)
  ) {
    return null;
  }

  try {
    const url = new URL(value);

    if (
      url.protocol !== "https:" &&
      url.protocol !== "http:"
    ) {
      return null;
    }

    if (!url.hostname || url.username || url.password) {
      return null;
    }

    return url.href;

  } catch {
    return null;
  }
}

function heatLevel(value, max) {
  value = count(value);
  max = count(max);

  if (value === 0 || max === 0) {
    return 0;
  }

  return Math.min(
    5,
    Math.max(1, Math.ceil(value / max * 5))
  );
}

function peakIndex(values) {
  let index = -1;
  let max = 0;

  values.forEach((value, i) => {
    const number = count(value);

    if (number > max) {
      max = number;
      index = i;
    }
  });

  return index;
}

function chartLabel(label, bucket) {
  label = String(label);

  if (bucket === "hour") {
    // Includes the offset to distinguish repeated
    // hours during autumn daylight-saving changes.
    return label.slice(11, 16) +
      " " +
      label.slice(19);
  }

  if (bucket === "day") {
    return label.slice(5);
  }

  return label;
}

function formatRange(period) {
  const start = new Date(period.start);

  // The backend's end boundary is exclusive.
  const end = new Date(
    new Date(period.end).getTime() - 1000
  );

  return (
    dateFormat.format(start) +
    " — " +
    dateFormat.format(end)
  );
}

function createCell(doc, value, numeric = false) {
  const cell = doc.createElement("td");

  if (numeric) {
    cell.className = "numeric";
  }

  if (value && typeof value === "object" && value.nodeType === 1) {
    cell.appendChild(value);
  } else {
    cell.textContent = String(value ?? "");
  }

  return cell;
}

/* =========================================
   DOM RENDERING
========================================= */

function element(tag, className = "", text = "") {
  const node = document.createElement(tag);

  if (className) {
    node.className = className;
  }

  node.textContent = text;

  return node;
}

function empty(container, message = "No data for this period.") {
  container.replaceChildren(
    element("p", "empty", message)
  );
}

function renderTable(
  container,
  columns,
  rows,
  numericColumns = []
) {

  if (rows.length === 0) {
    empty(container);
    return;
  }

  const table = element("table", "data-table");

  const head = document.createElement("thead");
  const headerRow = document.createElement("tr");

  columns.forEach((column, i) => {
    const th = element("th", "", column);

    th.scope = "col";

    if (numericColumns.includes(i)) {
      th.className = "numeric";
    }

    headerRow.appendChild(th);
  });

  head.appendChild(headerRow);

  const body = document.createElement("tbody");

  rows.forEach(values => {

    const row = document.createElement("tr");

    values.forEach((value, i) => {

      row.appendChild(
        createCell(
          document,
          value,
          numericColumns.includes(i)
        )
      );
    });

    body.appendChild(row);
  });

  table.append(head, body);

  container.replaceChildren(table);
}

function metricCard({
  label,
  value,
  color = "",
  note = "",
  change
}) {

  const card = element("article", "metric-card");

  card.append(
    element("div", "metric-label", label),

    element(
      "div",
      "metric-value " + color,
      value
    )
  );

  if (change !== undefined) {

    const formatted = formatChange(change);

    card.appendChild(
      element(
        "div",
        "metric-note " + formatted.className,
        formatted.text
      )
    );
  }

  if (note) {
    card.appendChild(
      element("div", "metric-note", note)
    );
  }

  return card;
}

function renderSummary(analytics) {

  const summary = analytics.summary;

  const changes =
    analytics.comparison?.change_percent ?? {};

  const cards = [
    {
      label: "Page views",
      value: formatNumber(summary.page_views),
      color: "purple",
      change: changes.page_views
    },
    {
      label: "Unique visitors",
      value: formatNumber(summary.unique_visitors),
      change: changes.unique_visitors
    },
    {
      label: "New visitors",
      value: formatNumber(summary.new_visitors),
      change: changes.new_visitors
    },
    {
      label: "Returning visitors",
      value: formatNumber(summary.returning_visitors),
      change: changes.returning_visitors,
      note: "First seen before this period"
    },
    {
      label: "Repeat visitors",
      value: formatNumber(summary.repeat_visitors),
      note: "Multiple sessions within this period"
    },
    {
      label: "Article clicks",
      value: formatNumber(summary.link_clicks),
      color: "green",
      change: changes.link_clicks
    },
    {
      label: "Sessions",
      value: formatNumber(summary.sessions),
      change: changes.sessions
    },
    {
      label: "Average session",
      value: formatDuration(summary.avg_session_seconds),
      note: "Estimated browsing duration"
    },
    {
      label: "Clicks per 100 views",
      value: count(summary.clicks_per_100_views).toFixed(1),
      note: "Outbound clicks, not article-impression CTR"
    },
    {
      label: "Active visitors",
      value: formatNumber(analytics.active_visitors),
      color: "green",
      note: "Recorded activity in the last five minutes"
    }
  ];

  document.getElementById("summary").replaceChildren(
    ...cards.map(metricCard)
  );
}

/* =========================================
   SVG CHARTS
========================================= */

function svgElement(tag, attributes = {}) {

  const node = document.createElementNS(
    "http://www.w3.org/2000/svg",
    tag
  );

  Object.entries(attributes).forEach(([key, value]) => {
    node.setAttribute(key, String(value));
  });

  return node;
}

function svgText(svg, x, y, text, anchor = "middle") {

  const node = svgElement("text", {
    x,
    y,
    "text-anchor": anchor
  });

  node.textContent = text;

  svg.appendChild(node);
}

function svgTitle(node, text) {

  const title = svgElement("title");

  title.textContent = text;

  node.appendChild(title);
}

function chartScale(points) {

  const max = points.reduce(
    (highest, point) => Math.max(
      highest,
      count(point.page_views),
      count(point.link_clicks)
    ),
    0
  );

  return Math.max(
    4,
    Math.ceil(max / 4) * 4
  );
}

function renderChart(
  container,
  points,
  bucket,
  type = "line"
) {

  if (!points.length) {
    empty(container);
    return;
  }

  const width = 1000;
  const height = 300;

  const left = 75;
  const right = 25;
  const top = 20;
  const bottom = 55;

  const plotWidth = width - left - right;
  const plotHeight = height - top - bottom;

  const max = chartScale(points);

  const svg = svgElement("svg", {
    viewBox: `0 0 ${width} ${height}`,
    class: "chart",
    role: "img",
    "aria-label": "Page views and article clicks over time"
  });

  const spacing = plotWidth / points.length;

  const x = i =>
    type === "bar"
      ? left + spacing * (i + 0.5)
      : left + (
          points.length === 1
            ? plotWidth / 2
            : plotWidth * i / (points.length - 1)
        );

  const y = value =>
    top + plotHeight -
    count(value) / max * plotHeight;

  for (let i = 0; i <= 4; i++) {

    const value = max * i / 4;
    const position = y(value);

    svg.appendChild(
      svgElement("line", {
        x1: left,
        x2: width - right,
        y1: position,
        y2: position,
        class: "chart-grid"
      })
    );

    svgText(
      svg,
      left - 12,
      position + 4,
      formatNumber(value),
      "end"
    );
  }

  const series = [
    {
      key: "page_views",
      lineClass: "chart-views",
      dotClass: "view-dot",
      barClass: "view-bar",
      name: "Views"
    },
    {
      key: "link_clicks",
      lineClass: "chart-clicks",
      dotClass: "click-dot",
      barClass: "click-bar",
      name: "Clicks"
    }
  ];

  series.forEach((seriesItem, seriesIndex) => {

    if (type === "line") {

      const path = points
        .map((point, i) =>
          `${i === 0 ? "M" : "L"} ` +
          `${x(i)} ${y(point[seriesItem.key])}`
        )
        .join(" ");

      svg.appendChild(
        svgElement("path", {
          d: path,
          class: seriesItem.lineClass
        })
      );
    }

    points.forEach((point, i) => {

      const value = count(point[seriesItem.key]);

      let marker;

      if (type === "bar") {

        const barWidth = Math.min(20, spacing * 0.32);

        marker = svgElement("rect", {
          x:
            x(i) +
            (seriesIndex === 0 ? -barWidth : 0),

          y: y(value),
          width: barWidth,

          height:
            top + plotHeight - y(value),

          rx: 2,
          class: seriesItem.barClass
        });

      } else {

        marker = svgElement("circle", {
          cx: x(i),
          cy: y(value),
          r: points.length > 100 ? 2 : 3,
          class: seriesItem.dotClass
        });
      }

      svgTitle(
        marker,
        `${point.label}\n` +
        `${seriesItem.name}: ${formatNumber(value)}`
      );

      svg.appendChild(marker);
    });
  });

  const labelStep = Math.max(
    1,
    Math.ceil(points.length / 9)
  );

  points.forEach((point, i) => {

    if (
      i % labelStep !== 0 &&
      i !== points.length - 1
    ) {
      return;
    }

    // Avoid overlapping the final label.
    if (
      i !== points.length - 1 &&
      i + labelStep > points.length - 1 &&
      points.length - 1 - i < labelStep / 2
    ) {
      return;
    }

    svgText(
      svg,
      x(i),
      height - 23,
      chartLabel(point.label, bucket)
    );
  });

  container.replaceChildren(svg);
}

function renderTraffic(analytics) {

  const points = analytics.traffic ?? [];

  renderChart(
    document.getElementById("traffic-chart"),
    points,
    analytics.period.bucket
  );

  renderTable(
    document.getElementById("traffic-data"),
    ["Date / time", "Views", "Clicks"],

    points.map(point => [
      point.label,
      formatNumber(point.page_views),
      formatNumber(point.link_clicks)
    ]),

    [1, 2]
  );

  document.getElementById(
    "traffic-description"
  ).textContent =
    `Grouped by ${analytics.period.bucket} · ${TIMEZONE}`;
}

/* =========================================
   VISITOR COMPOSITION
========================================= */

function renderVisitors(analytics) {

  const summary = analytics.summary;

  const total = count(summary.unique_visitors);
  const newVisitors = count(summary.new_visitors);
  const returning = count(summary.returning_visitors);

  const circumference = 2 * Math.PI * 45;

  const newRatio = total > 0
    ? Math.min(1, newVisitors / total)
    : 0;

  const svg = svgElement("svg", {
    viewBox: "0 0 120 120",
    class: "visitor-ring",
    role: "img",

    "aria-label":
      `${newVisitors} new visitors, ` +
      `${returning} returning visitors`
  });

  svg.appendChild(
    svgElement("circle", {
      cx: 60,
      cy: 60,
      r: 45,
      fill: "none",
      stroke: total > 0 ? "#48b882" : "#222b38",
      "stroke-width": 13
    })
  );

  if (total > 0) {

    svg.appendChild(
      svgElement("circle", {
        cx: 60,
        cy: 60,
        r: 45,
        fill: "none",
        stroke: "#a47aff",
        "stroke-width": 13,

        "stroke-dasharray":
          `${circumference * newRatio} ${circumference}`,

        transform: "rotate(-90 60 60)"
      })
    );
  }

  const value = svgElement("text", {
    x: 60,
    y: 58,
    "text-anchor": "middle",
    "font-size": 14,
    "font-weight": 600
  });

  value.textContent = formatNumber(total);

  const label = svgElement("text", {
    x: 60,
    y: 74,
    "text-anchor": "middle",
    "font-size": 9
  });

  label.textContent = "Visitors";

  svg.append(value, label);

  const breakdown = element(
    "div",
    "visitor-breakdown"
  );

  [
    ["New visitors", newVisitors],
    ["Returning visitors", returning],
    ["Repeat visitors", summary.repeat_visitors]
  ].forEach(([name, value]) => {

    const row = element("div", "visitor-row");

    const share = total > 0
      ? count(value) / total * 100
      : 0;

    row.append(
      element("span", "", name),

      element(
        "strong",
        "",
        `${formatNumber(value)} (${share.toFixed(1)}%)`
      )
    );

    breakdown.appendChild(row);
  });

  document.getElementById(
    "visitor-chart"
  ).replaceChildren(svg, breakdown);

  document.getElementById(
    "visitor-note"
  ).textContent =
    analytics.period.kind === "all"
  
      ? "Analytics events are retained for 365 days. " +
        "Some visitors may have first been seen before " +
        "the retained period."
  
      : "Returning visitors were first seen before " +
        "the selected period. Repeat visitors may " +
        "overlap with either group.";
}

/* =========================================
   CATEGORY RANKINGS
========================================= */

function renderCategories(categories) {

  renderTable(
    document.getElementById("categories"),

    [
      "Category",
      "Views",
      "Clicks",
      "Visitors",
      "View share",
      "Clicks / 100"
    ],

    categories.map(category => [

      category.category,

      formatNumber(category.page_views),
      formatNumber(category.link_clicks),

      formatNumber(category.unique_visitors),

      formatPercent(category.view_share),

      count(
        category.clicks_per_100_views
      ).toFixed(1)
    ]),

    [1, 2, 3, 4, 5]
  );
}

/* =========================================
   HOURLY TRAFFIC
========================================= */

function renderHourly(hourly) {

  const points = hourly.map(hour => ({
    ...hour,

    label:
      String(hour.hour).padStart(2, "0") + ":00"
  }));

  renderChart(
    document.getElementById("hourly-chart"),
    points,
    "clock",
    "bar"
  );

  renderTable(
    document.getElementById("hourly-data"),
    ["Hour", "Views", "Clicks"],

    points.map(point => [
      point.label,
      formatNumber(point.page_views),
      formatNumber(point.link_clicks)
    ]),

    [1, 2]
  );

  const peak = peakIndex(
    points.map(point => point.page_views)
  );

  document.getElementById(
    "peak-hour"
  ).textContent =
    peak === -1

      ? "No recorded page views"

      : `Peak hour: ${points[peak].label} · ` +
        `${formatNumber(points[peak].page_views)} views`;
}

/* =========================================
   HEATMAP
========================================= */

function renderHeatmap(values) {

  const heatmap = DAYS.map((_, day) =>
    Array.from(
      { length: 24 },
      (_, hour) => count(values[day]?.[hour])
    )
  );

  const max = Math.max(0, ...heatmap.flat());

  const table = element("table", "heatmap");

  const head = document.createElement("thead");
  const header = document.createElement("tr");

  header.appendChild(element("th", "", "Day"));

  for (let hour = 0; hour < 24; hour++) {

    const th = element(
      "th",
      "",
      String(hour).padStart(2, "0")
    );

    th.scope = "col";

    header.appendChild(th);
  }

  head.appendChild(header);

  const body = document.createElement("tbody");

  heatmap.forEach((hours, day) => {

    const row = document.createElement("tr");

    const th = element(
      "th",
      "",
      DAYS[day].slice(0, 3)
    );

    th.scope = "row";

    row.appendChild(th);

    hours.forEach((value, hour) => {

      const cell = element(
        "td",
        "heat-" + heatLevel(value, max),
        value > 0 ? formatNumber(value) : "·"
      );

      const label =
        `${DAYS[day]} ` +
        `${String(hour).padStart(2, "0")}:00` +
        ` — ${formatNumber(value)} views`;

      cell.title = label;

      cell.setAttribute("aria-label", label);

      row.appendChild(cell);
    });

    body.appendChild(row);
  });

  table.append(head, body);

  document.getElementById(
    "heatmap"
  ).replaceChildren(table);

  const dailyTotals = heatmap.map(hours =>
    hours.reduce((sum, value) => sum + value, 0)
  );

  const peak = peakIndex(dailyTotals);

  document.getElementById(
    "peak-weekday"
  ).textContent =
    peak === -1

      ? "No recorded page views"

      : `Most traffic: ${DAYS[peak]} · ` +
        `${formatNumber(dailyTotals[peak])} total views`;
}

/* =========================================
   PUBLISHERS AND ARTICLES
========================================= */

function renderPublishers(publishers) {

  renderTable(
    document.getElementById("publishers"),

    ["Rank", "Publisher", "Clicks"],

    publishers.map((publisher, i) => [
      i + 1,
      publisher.source,
      formatNumber(publisher.link_clicks)
    ]),

    [0, 2]
  );
}

function renderArticles(articles) {

  const rows = articles.map((article, i) => {

    const url = safeArticleURL(article.article_url);

    const title = article.article_title ||
      article.article_id;

    let articleLabel = title;

    if (url) {

      const link = element("a", "", title);

      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";

      articleLabel = link;
    }

    return [
      i + 1,
      articleLabel,
      article.source,
      formatNumber(article.link_clicks)
    ];
  });

  renderTable(
    document.getElementById("articles"),

    ["Rank", "Article", "Publisher", "Clicks"],

    rows,

    [0, 3]
  );
}

/* =========================================
   TECHNICAL SERVER METRICS
========================================= */

function renderServerMetrics(data) {

  const cards = [
    {
      label: "Total API requests",
      value: formatNumber(data.total_visits),
      note: "Historical persisted requests"
    },
    {
      label: "Unique IP hashes today",
      value: formatNumber(data.unique_today),
      note: "Legacy technical metric · UTC day"
    },
    {
      label: "Concurrent requests",
      value: formatNumber(data.active_connections),
      color: "green",
      note: "Current in-flight API requests"
    }
  ];

  document.getElementById(
    "server-metrics"
  ).replaceChildren(
    ...cards.map(metricCard)
  );

  const endpoints = Object.entries(
    data.endpoints ?? {}
  ).sort(
    (a, b) => count(b[1]) - count(a[1]) ||
      a[0].localeCompare(b[0])
  );

  renderTable(
    document.getElementById("endpoints"),

    ["Endpoint", "Requests"],

    endpoints.map(([path, visits]) => [
      path,
      formatNumber(visits)
    ]),

    [1]
  );
}

/* =========================================
   DASHBOARD
========================================= */

function renderDashboard(data) {

  const analytics = data.analytics;

  if (!analytics?.summary || !analytics?.period) {
    throw new Error("Invalid analytics response.");
  }

  document.getElementById(
    "range-label"
  ).textContent = formatRange(analytics.period);

  document.getElementById(
    "timezone"
  ).textContent = analytics.period.timezone;

  document.getElementById(
    "comparison-label"
  ).textContent = analytics.comparison

    ? "Compared with: " +
      formatRange(analytics.comparison.period)

    : "No previous-period comparison";

  renderSummary(analytics);
  renderTraffic(analytics);
  renderVisitors(analytics);

  renderCategories(analytics.categories ?? []);
  renderHourly(analytics.hourly ?? []);
  renderHeatmap(analytics.heatmap ?? []);

  renderPublishers(analytics.publishers ?? []);
  renderArticles(analytics.articles ?? []);

  renderServerMetrics(data);
}

/* =========================================
   HTTP AND FILTER CONTROLS
========================================= */

function initDashboard() {

  const get = id => document.getElementById(id);

  const form = get("filters");

  const period = get("period");
  const date = get("date");

  const from = get("from");
  const to = get("to");

  const refresh = get("refresh-btn");
  const logout = get("logout-btn");

  let appliedQuery = buildQuery({
    period: "month"
  });

  let controller = null;
  let requestVersion = 0;

  let loading = false;
  let hasData = false;

  function setStatus(message, type = "") {

    const status = get("status");

    status.className =
      "status" + (type ? " " + type : "");

    status.textContent = message;
  }
  
    function updateFields() {
    
      const today = athensToday();
    
      date.max = today;
      from.max = today;
      to.max = today;
    
      const custom = period.value === "custom";
    
      const showDate =
        !custom && period.value !== "all";
    
      get("date-field").hidden = !showDate;
      get("from-field").hidden = !custom;
      get("to-field").hidden = !custom;
    
      date.disabled = !showDate;
    
      from.disabled = !custom;
      to.disabled = !custom;
    
      from.required = custom;
      to.required = custom;
    
      if (custom) {
    
        if (!from.value) {
          from.value = today.slice(0, 7) + "-01";
        }
    
        if (!to.value) {
          to.value = today;
        }
      }
    }

  async function load() {

    const version = ++requestVersion;

    controller?.abort();

    const request = new AbortController();

    controller = request;
    loading = true;

    refresh.disabled = true;

    setStatus("Refreshing analytics...");

    const timeout = setTimeout(
      () => request.abort(),
      15000
    );

    try {

      const response = await fetch(
        "/admin/api/stats?" + appliedQuery,
        {
          method: "GET",
          credentials: "same-origin",
          cache: "no-store",
          signal: request.signal,

          headers: {
            Accept: "application/json"
          }
        }
      );

      if (version !== requestVersion) return;

      if (
        response.status === 401 ||
        response.status === 403 ||
        response.redirected
      ) {
        window.location.replace("/admin/login");
        return;
      }

      if (!response.ok) {

        if (response.status === 400) {
          throw new Error("Invalid statistics period.");
        }

        throw new Error(
          `Statistics request failed (${response.status}).`
        );
      }

      const data = await response.json();

      if (version !== requestVersion) return;

      renderDashboard(data);

      hasData = true;

      get("last-updated").textContent =
        "Updated " + dateFormat.format(new Date());

      setStatus("Analytics up to date", "success");

    } catch (error) {

      if (version !== requestVersion) return;

      const message = error.name === "AbortError"

        ? "Statistics request timed out."

        : error.message;

      setStatus(
        message +
        (hasData ? " Showing last successful data." : ""),
        "error"
      );

    } finally {

      clearTimeout(timeout);

      if (version === requestVersion) {

        controller = null;
        loading = false;

        refresh.disabled = false;
      }
    }
  }

  period.addEventListener(
    "change",
    updateFields
  );

  form.addEventListener("submit", event => {

    event.preventDefault();

    updateFields();

    try {

      appliedQuery = buildQuery({
        period: period.value,
        date: date.value,
        from: from.value,
        to: to.value
      });

      void load();

    } catch (error) {

      setStatus(error.message, "error");
    }
  });

  refresh.addEventListener("click", () => {
    void load();
  });

  logout.addEventListener("click", async () => {

    logout.disabled = true;

    try {

      const response = await fetch(
        "/admin/logout",
        {
          method: "POST",
          credentials: "same-origin",
          cache: "no-store",
          referrerPolicy: "strict-origin"
        }
      );

      if (!response.ok) {
        throw new Error("Logout failed.");
      }

      requestVersion++;

      controller?.abort();

      window.location.replace("/admin/login");

    } catch (error) {

      logout.disabled = false;

      setStatus(error.message, "error");
    }
  });

  window.setInterval(() => {

    if (!document.hidden && !loading) {
      void load();
    }

  }, REFRESH_INTERVAL);

  document.addEventListener(
    "visibilitychange",
    () => {

      if (!document.hidden && !loading) {
        void load();
      }
    }
  );

  updateFields();

  void load();
}

/* =========================================
   TEST EXPORTS / BROWSER INITIALIZATION
========================================= */

if (typeof module !== "undefined" && module.exports) {

  module.exports = {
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
  };
}

if (typeof document !== "undefined") {
  initDashboard();
}