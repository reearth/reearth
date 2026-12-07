import { LayerAppearanceTypes } from "@reearth/core";
import type { LayerStyle } from "@reearth/services/api/layerStyle";

import { appearanceNodes } from "../features/Editor/Map/LayerStylePanel/Editor/StyleInterface/appearanceNodes";
import { AppearanceType } from "../features/Editor/Map/LayerStylePanel/Editor/StyleInterface/types";
import { defaultStyle } from "../features/Editor/Map/LayerStylePanel/PresetLayerStyle/presets";

// Styles saved before emptied number fields were stored as "no value" may
// still contain `""`. Core's defaults only apply to `undefined` (e.g. point
// size would become 0), so drop those keys before the style reaches core.
const removeEmptyNumberValues = (
  value: Partial<LayerAppearanceTypes>
): Partial<LayerAppearanceTypes> => {
  let changed = false;
  const result = Object.fromEntries(
    Object.entries(value).map(([type, appearance]) => {
      const nodes = appearanceNodes[type as AppearanceType];
      if (!nodes || appearance === null || typeof appearance !== "object") {
        return [type, appearance];
      }
      const entries = Object.entries(appearance as Record<string, unknown>);
      const filtered = entries.filter(
        ([key, v]) =>
          !(
            v === "" &&
            nodes.find((n) => n.id === key)?.field === "number"
          )
      );
      if (filtered.length === entries.length) return [type, appearance];
      changed = true;
      return [type, Object.fromEntries(filtered)];
    })
  );
  return changed ? (result as Partial<LayerAppearanceTypes>) : value;
};

export const getLayerStyleValue = (
  layerStyles: LayerStyle[] | undefined,
  id?: string,
  type?: string
) => {
  const layerStyleValue: Partial<LayerAppearanceTypes> | undefined =
    layerStyles?.find((a) => a.id === id)?.value;

  const typeInLowercase = type?.toLowerCase() ?? "";

  if (layerStyleValue !== null && typeof layerStyleValue === "object") {
    return removeEmptyNumberValues(layerStyleValue);
  }

  if (["czml", "kml"].includes(typeInLowercase)) return {};

  return defaultStyle.style;
};
