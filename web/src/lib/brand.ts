export const brandPresets = [
  { id: "mypos-emerald", name: "MyPOS", domain: "mypos.example.id", initials: "MP", accentColor: "#087f5b", accentStrong: "#056649", accentSoft: "#e6f4ef" },
  { id: "mypos-blue", name: "MyPOS Blue", domain: "blue.mypos.example.id", initials: "MP", accentColor: "#175cd3", accentStrong: "#1849a9", accentSoft: "#eaf1fe" },
  { id: "mypos-graphite", name: "MyPOS Graphite", domain: "graphite.mypos.example.id", initials: "MP", accentColor: "#3f4a46", accentStrong: "#29312e", accentSoft: "#eceeed" },
  { id: "mypos-terracotta", name: "MyPOS Terracotta", domain: "terracotta.mypos.example.id", initials: "MP", accentColor: "#b54708", accentStrong: "#93370d", accentSoft: "#fdf0e6" },
  { id: "brand-netral", name: "Brand Netral", domain: "brand.example.id", initials: "BN", accentColor: "#6941c6", accentStrong: "#53389e", accentSoft: "#f1ecfb" },
] as const;

export type BrandPreset = (typeof brandPresets)[number];
export const defaultBrand = brandPresets[0];
