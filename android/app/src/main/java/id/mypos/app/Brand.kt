package id.mypos.app

data class BrandPreset(
    val id: String,
    val name: String,
    val accentColorHex: String,
)

object BrandPresets {
    val all = listOf(
        BrandPreset("mypos-emerald", "MyPOS", "#087F5B"),
        BrandPreset("mypos-blue", "MyPOS Blue", "#175CD3"),
        BrandPreset("mypos-graphite", "MyPOS Graphite", "#3F4A46"),
        BrandPreset("mypos-terracotta", "MyPOS Terracotta", "#B54708"),
        BrandPreset("brand-netral", "Brand Netral", "#6941C6"),
    )
}

object ApiConfig {
    val baseUrl: String = BuildConfig.API_BASE_URL
}
