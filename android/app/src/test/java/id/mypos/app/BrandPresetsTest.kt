package id.mypos.app

import org.junit.Assert.assertEquals
import org.junit.Test

class BrandPresetsTest {
    @Test
    fun presetsStayNeutral() {
        assertEquals(5, BrandPresets.all.size)
        assertEquals("mypos-emerald", BrandPresets.all.first().id)
    }
}
