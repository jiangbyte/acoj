package io.charlie.web.modular.task.library;

import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.mapper.DataLibraryMapper;
import io.charlie.web.modular.data.submit.entity.DataSubmit;
import io.charlie.web.modular.data.submit.mapper.DataSubmitMapper;
import io.charlie.web.modular.task.library.dto.Library;
import io.charlie.web.modular.task.library.handle.LibraryHandleMessage;
import io.charlie.web.utils.similarity.utils.CodeTokenUtil;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import org.junit.jupiter.api.Test;

import java.lang.reflect.Proxy;
import java.util.Date;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;

class LibraryHandleMessageTest {

    @Test
    void olderSubmitDoesNotOverwriteNewerLibraryRow() {
        Store store = new Store();
        store.library = library("lib-1", "20", new Date(2_000L), "new code");
        store.submits.put("10", submit("10", new Date(1_000L)));
        store.submits.put("20", submit("20", new Date(2_000L)));

        LibraryHandleMessage handler = handler(store);
        handler.processLibraryRecord(message("10", "old code"));

        assertEquals("20", store.library.getSubmitId());
        assertEquals("new code", store.library.getCode());
        assertEquals(0, store.updates.get());
    }

    @Test
    void newerSubmitReplacesOlderLibraryRow() {
        Store store = new Store();
        store.library = library("lib-1", "10", new Date(1_000L), "old code");
        store.submits.put("10", submit("10", new Date(1_000L)));
        store.submits.put("20", submit("20", new Date(2_000L)));

        LibraryHandleMessage handler = handler(store);
        handler.processLibraryRecord(message("20", "new code"));

        assertEquals("20", store.updated.get().getSubmitId());
        assertEquals("new code", store.updated.get().getCode());
        assertEquals(new Date(2_000L), store.updated.get().getSubmitTime());
        assertEquals(1, store.updates.get());
    }

    @Test
    void missingCurrentRowInsertsIncomingSubmit() {
        Store store = new Store();
        store.submits.put("20", submit("20", new Date(2_000L)));

        LibraryHandleMessage handler = handler(store);
        handler.processLibraryRecord(message("20", "new code"));

        assertEquals("20", store.inserted.get().getSubmitId());
        assertEquals("new code", store.inserted.get().getCode());
        assertNull(store.updated.get());
    }

    private static LibraryHandleMessage handler(Store store) {
        return new LibraryHandleMessage(
                null,
                null,
                libraryMapper(store),
                submitMapper(store),
                new FakeTokenUtil()
        );
    }

    private static Library message(String submitId, String code) {
        Library library = new Library();
        library.setUserId("u1");
        library.setProblemId("p1");
        library.setLanguage("java");
        library.setModuleType("PROBLEM");
        library.setModuleId("p1");
        library.setSubmitId(submitId);
        library.setCode(code);
        return library;
    }

    private static DataLibrary library(String id, String submitId, Date submitTime, String code) {
        DataLibrary library = new DataLibrary();
        library.setId(id);
        library.setSubmitId(submitId);
        library.setSubmitTime(submitTime);
        library.setCode(code);
        library.setDeleted(false);
        return library;
    }

    private static DataSubmit submit(String id, Date createTime) {
        DataSubmit submit = new DataSubmit();
        submit.setId(id);
        submit.setCreateTime(createTime);
        return submit;
    }

    private static DataLibraryMapper libraryMapper(Store store) {
        return (DataLibraryMapper) Proxy.newProxyInstance(
                DataLibraryMapper.class.getClassLoader(),
                new Class<?>[]{DataLibraryMapper.class},
                (proxy, method, args) -> switch (method.getName()) {
                    case "selectByBusinessKeyForUpdate" -> store.library;
                    case "updateById" -> {
                        DataLibrary patch = (DataLibrary) args[0];
                        store.updated.set(patch);
                        store.updates.incrementAndGet();
                        if (store.library != null) {
                            store.library.setSubmitId(patch.getSubmitId());
                            store.library.setSubmitTime(patch.getSubmitTime());
                            store.library.setCode(patch.getCode());
                        }
                        yield 1;
                    }
                    case "insert" -> {
                        store.inserted.set((DataLibrary) args[0]);
                        yield 1;
                    }
                    case "reviveByBusinessKey" -> 1;
                    default -> throw new UnsupportedOperationException(method.getName());
                });
    }

    private static DataSubmitMapper submitMapper(Store store) {
        return (DataSubmitMapper) Proxy.newProxyInstance(
                DataSubmitMapper.class.getClassLoader(),
                new Class<?>[]{DataSubmitMapper.class},
                (proxy, method, args) -> switch (method.getName()) {
                    case "selectById" -> store.submits.get(String.valueOf(args[0]));
                    default -> throw new UnsupportedOperationException(method.getName());
                });
    }

    private static final class Store {
        private DataLibrary library;
        private final Map<String, DataSubmit> submits = new HashMap<>();
        private final AtomicReference<DataLibrary> updated = new AtomicReference<>();
        private final AtomicReference<DataLibrary> inserted = new AtomicReference<>();
        private final AtomicInteger updates = new AtomicInteger();
    }

    private static final class FakeTokenUtil extends CodeTokenUtil {
        private FakeTokenUtil() {
            super(null);
        }

        @Override
        public TokenDetail getCodeTokensDetail(String language, String code) {
            TokenDetail detail = new TokenDetail();
            detail.setTokens(List.of(1, 2, 3, 4, 5, 6, 7, 8));
            detail.setTokenNames(List.of("A"));
            detail.setTokenTexts(List.of("a"));
            return detail;
        }
    }
}
