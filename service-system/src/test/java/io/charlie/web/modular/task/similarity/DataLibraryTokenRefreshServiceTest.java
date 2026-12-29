package io.charlie.web.modular.task.similarity;

import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.mapper.DataLibraryMapper;
import io.charlie.web.modular.task.similarity.service.DataLibraryTokenRefreshService;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import org.junit.jupiter.api.Test;

import java.lang.reflect.Proxy;
import java.util.List;
import java.util.concurrent.atomic.AtomicReference;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

class DataLibraryTokenRefreshServiceTest {

    @Test
    void skipsWriteWhenSourceChangedConcurrently() {
        AtomicReference<DataLibrary> update = new AtomicReference<>();
        DataLibraryMapper mapper = mapperProxy(
                library("lib-1", "submit-2", "cpp", "new code"), update);
        DataLibraryTokenRefreshService service = new DataLibraryTokenRefreshService(mapper);

        boolean updated = service.updateTokensIfSnapshotUnchanged(
                "lib-1", "submit-1", "cpp", "old code", tokenDetail());

        assertFalse(updated);
        assertNull(update.get());
    }

    @Test
    void updatesTokensAtomicallyWhenSnapshotMatches() {
        AtomicReference<DataLibrary> update = new AtomicReference<>();
        DataLibraryMapper mapper = mapperProxy(
                library("lib-1", "submit-1", "cpp", "same code"), update);
        DataLibraryTokenRefreshService service = new DataLibraryTokenRefreshService(mapper);

        boolean updated = service.updateTokensIfSnapshotUnchanged(
                "lib-1", "submit-1", "cpp", "same code", tokenDetail());

        assertTrue(updated);
        DataLibrary patch = update.get();
        assertEquals("lib-1", patch.getId());
        assertEquals(List.of(1, 2, 3), patch.getCodeToken());
        assertEquals(List.of("A", "B", "C"), patch.getCodeTokenName());
        assertEquals(List.of("a", "b", "c"), patch.getCodeTokenTexts());
    }

    private static DataLibraryMapper mapperProxy(DataLibrary current, AtomicReference<DataLibrary> update) {
        return (DataLibraryMapper) Proxy.newProxyInstance(
                DataLibraryMapper.class.getClassLoader(),
                new Class<?>[]{DataLibraryMapper.class},
                (proxy, method, args) -> switch (method.getName()) {
                    case "selectVersionByIdForUpdate" -> current;
                    case "updateById" -> {
                        update.set((DataLibrary) args[0]);
                        yield 1;
                    }
                    default -> throw new UnsupportedOperationException(method.getName());
                });
    }

    private static DataLibrary library(String id, String submitId, String language, String code) {
        DataLibrary library = new DataLibrary();
        library.setId(id);
        library.setSubmitId(submitId);
        library.setLanguage(language);
        library.setCode(code);
        return library;
    }

    private static TokenDetail tokenDetail() {
        TokenDetail detail = new TokenDetail();
        detail.setTokens(List.of(1, 2, 3));
        detail.setTokenNames(List.of("A", "B", "C"));
        detail.setTokenTexts(List.of("a", "b", "c"));
        return detail;
    }
}
