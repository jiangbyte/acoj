package io.charlie.web.utils.similarity;

import io.charlie.web.utils.similarity.utils.TokenParseSupport;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotEquals;

class TokenParseSupportTest {

    @Test
    void cacheKeyUsesSha256AndAvoidsHashCodeCollision() {
        assertEquals("Aa".hashCode(), "BB".hashCode());
        String left = TokenParseSupport.cacheKey("cpp", "Aa");
        String right = TokenParseSupport.cacheKey("cpp", "BB");
        assertNotEquals(left, right);
        assertEquals(64, left.length());
        assertEquals(left, TokenParseSupport.cacheKey("cpp", "Aa"));
        assertNotEquals(left, TokenParseSupport.cacheKey("c", "Aa"));
    }
}
