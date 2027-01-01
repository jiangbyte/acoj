package io.charlie.web.modular.task.library;

import io.charlie.web.modular.task.library.handle.LibrarySubmitOrder;
import org.junit.jupiter.api.Test;

import java.util.Date;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class LibrarySubmitOrderTest {

    @Test
    void newerSubmitTimeWins() {
        Date older = new Date(1_000L);
        Date newer = new Date(2_000L);
        assertTrue(LibrarySubmitOrder.incomingShouldReplace(older, "10", newer, "11"));
        assertFalse(LibrarySubmitOrder.incomingShouldReplace(newer, "11", older, "10"));
    }

    @Test
    void sameSubmitIdCanRefresh() {
        Date time = new Date(1_000L);
        assertTrue(LibrarySubmitOrder.incomingShouldReplace(time, "11", time, "11"));
    }

    @Test
    void sameTimeUsesNumericSubmitId() {
        Date time = new Date(1_000L);
        assertTrue(LibrarySubmitOrder.incomingShouldReplace(time, "9", time, "10"));
        assertFalse(LibrarySubmitOrder.incomingShouldReplace(time, "10", time, "9"));
    }
}
