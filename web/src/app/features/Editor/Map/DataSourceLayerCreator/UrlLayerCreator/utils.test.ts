import { afterEach, describe, expect, it, vi } from "vitest";

import { checkResponse, inferFormat, isWmsUrl } from "./utils";

describe("isWmsUrl", () => {
  it.each([
    "https://maps.example.com/geoserver/wms",
    "https://maps.example.com/geoserver/wms/",
    "https://maps.example.com/cgi-bin/wms.cgi",
    "https://maps.example.com/cgi-bin/tokyo_wms.cgi?LAYERS=roads",
    "https://maps.example.com/ows?service=WMS&request=GetCapabilities",
    "https://maps.example.com/ows?SERVICE=wms"
  ])("recognises %s", (url) => {
    expect(isWmsUrl(url)).toBe(true);
  });

  it.each([
    "https://example.com/data/roads.geojson",
    "https://example.com/wms/roads.geojson",
    "https://example.com/ows?service=WFS",
    "not a url"
  ])("rejects %s", (url) => {
    expect(isWmsUrl(url)).toBe(false);
  });
});

describe("inferFormat", () => {
  it("picks WMS for a wms.cgi endpoint", () => {
    expect(inferFormat("https://maps.example.com/cgi-bin/wms.cgi")).toBe("wms");
  });

  it("still goes by the extension otherwise", () => {
    expect(inferFormat("https://example.com/data/roads.geojson")).toBe(
      "geojson"
    );
  });
});

describe("checkResponse (CZML)", () => {
  const check = (body: string) => {
    vi.stubGlobal("fetch", async () => new Response(body));
    return checkResponse(
      "https://example.com/data.czml",
      "czml",
      new AbortController().signal
    );
  };
  // Larger than the sample, so only the truncated-sample check runs.
  const pad = (packets: object[]) =>
    JSON.stringify([
      ...packets,
      ...Array.from({ length: 2000 }, (_, i) => ({ id: `p${i}`, name: "x" }))
    ]);

  afterEach(() => vi.unstubAllGlobals());

  it("accepts a document packet with a version", async () => {
    expect(await check('[{"id":"document","version":"1.0"}]')).toBeUndefined();
    expect(
      await check(pad([{ id: "document", version: "1.0" }]))
    ).toBeUndefined();
  });

  it("rejects a document packet without a version", async () => {
    expect(await check('[{"id":"document"}]')).toEqual({
      reason: "invalidData"
    });
    expect(await check(pad([{ id: "document" }]))).toEqual({
      reason: "invalidData"
    });
  });

  it("rejects a version Cesium can't read", async () => {
    expect(await check('[{"id":"document","version":1}]')).toEqual({
      reason: "invalidData"
    });
    expect(await check('[{"id":"document","version":"2.0"}]')).toEqual({
      reason: "invalidData"
    });
  });
});
