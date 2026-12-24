package id.mypos.app

/** A website the signed-in user can access, as returned by the API. */
data class WebsiteOption(
    val id: String,
    val name: String,
    val slug: String,
    val active: Boolean,
)

/**
 * Active website selection. Brand, catalog, shift, and the offline outbox
 * are all scoped to the active website; switching clears the cart and
 * never moves queued operations, shifts, or transactions between
 * websites. Archived websites cannot become active.
 */
class WebsiteSelection(websites: List<WebsiteOption>, storedWebsiteId: String?) {
    var websites: List<WebsiteOption> = websites
        private set

    var activeWebsite: WebsiteOption? =
        websites.firstOrNull { it.id == storedWebsiteId && it.active }
            ?: websites.firstOrNull { it.active }
        private set

    /** Returns true when the switch happened. The caller must reload
     *  brand and catalog and clear any cart or shift state. */
    fun switchTo(websiteId: String): Boolean {
        val target = websites.firstOrNull { it.id == websiteId && it.active } ?: return false
        if (target.id == activeWebsite?.id) return false
        activeWebsite = target
        return true
    }

    fun refresh(updated: List<WebsiteOption>) {
        websites = updated
        if (activeWebsite?.let { current -> updated.none { it.id == current.id && it.active } } == true) {
            activeWebsite = updated.firstOrNull { it.active }
        }
    }

    /** One outbox per website, so offline queues stay isolated. */
    fun outboxFor(websiteId: String): SyncOutbox = SyncOutbox(websiteId)
}
