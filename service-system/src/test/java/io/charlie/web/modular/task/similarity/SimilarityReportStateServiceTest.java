package io.charlie.web.modular.task.similarity;

import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.task.similarity.service.SimilarityProgressService;
import io.charlie.web.modular.task.similarity.service.SimilarityReportStateService;
import org.junit.jupiter.api.Test;

import java.lang.reflect.Proxy;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicReference;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class SimilarityReportStateServiceTest {

    @Test
    void marksProcessingReportFailed() {
        AtomicReference<TaskReports> updated = new AtomicReference<>();
        RecordingProgressService progress = new RecordingProgressService();
        SimilarityReportStateService service = new SimilarityReportStateService(
                mapperProxy(1, updated), progress);

        assertTrue(service.markFailed("report-1", "task-1", "worker failed"));

        assertEquals("FAILED", updated.get().getExecStatus());
        assertEquals("worker failed", updated.get().getExecMessage());
        assertEquals("task-1", progress.failedTaskId);
        assertEquals("worker failed", progress.failedMessage);
    }

    @Test
    void doesNotOverwriteCompletedReport() {
        AtomicReference<TaskReports> updated = new AtomicReference<>();
        RecordingProgressService progress = new RecordingProgressService();
        SimilarityReportStateService service = new SimilarityReportStateService(
                mapperProxy(0, updated), progress);

        assertFalse(service.markFailed("report-1", "task-1", "late failure"));

        assertEquals(0, progress.failCalls.get());
    }

    @Test
    void completesFailedReportWhenWorkerSucceeded() {
        AtomicReference<TaskReports> updated = new AtomicReference<>();
        RecordingProgressService progress = new RecordingProgressService();
        SimilarityReportStateService service = new SimilarityReportStateService(
                mapperProxy(1, updated), progress);

        TaskReports completed = new TaskReports();
        completed.setId("report-1");
        completed.setTaskId("task-1");

        assertTrue(service.markCompleted(completed));
        assertEquals("COMPLETED", updated.get().getExecStatus());
    }

    @Test
    void ignoresDuplicateCompletedWrite() {
        AtomicReference<TaskReports> updated = new AtomicReference<>();
        RecordingProgressService progress = new RecordingProgressService();
        SimilarityReportStateService service = new SimilarityReportStateService(
                mapperProxy(0, updated), progress);

        TaskReports completed = new TaskReports();
        completed.setId("report-1");

        assertFalse(service.markCompleted(completed));
    }

    private static TaskReportsMapper mapperProxy(int affectedRows, AtomicReference<TaskReports> updated) {
        return (TaskReportsMapper) Proxy.newProxyInstance(
                TaskReportsMapper.class.getClassLoader(),
                new Class<?>[]{TaskReportsMapper.class},
                (proxy, method, args) -> switch (method.getName()) {
                    case "update" -> {
                        updated.set((TaskReports) args[0]);
                        yield affectedRows;
                    }
                    default -> throw new UnsupportedOperationException(method.getName());
                });
    }

    private static class RecordingProgressService extends SimilarityProgressService {
        private String failedTaskId;
        private String failedMessage;
        private final AtomicInteger failCalls = new AtomicInteger();

        @Override
        public void failProgress(String taskId, String errorMessage) {
            failedTaskId = taskId;
            failedMessage = errorMessage;
            failCalls.incrementAndGet();
        }
    }
}
