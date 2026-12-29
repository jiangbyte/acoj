package io.charlie.web.modular.task.similarity;

import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.task.similarity.dto.SimilarityProgressDto;
import io.charlie.web.modular.task.similarity.service.SimilarityProgressService;
import org.junit.jupiter.api.Test;
import org.springframework.data.redis.core.HashOperations;
import org.springframework.data.redis.core.RedisTemplate;

import java.lang.reflect.Field;
import java.lang.reflect.Proxy;
import java.util.Collections;
import java.util.Date;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;

class SimilarityProgressServiceTest {

    @Test
    void returnsCompletedWhenRedisMissingButReportFinished() throws Exception {
        SimilarityProgressService service = new SimilarityProgressService();
        inject(service, "redisTemplate", emptyRedis());
        inject(service, "taskReportsMapper", mapperReturning(completedReport("task-done")));

        SimilarityProgressDto progress = service.getProgress("task-done");

        assertNotNull(progress);
        assertEquals("completed", progress.getStatus());
        assertEquals("task-done", progress.getTaskId());
        assertEquals(100.0, progress.getProgress());
    }

    @Test
    void overridesStaleProcessingWhenReportFailed() throws Exception {
        SimilarityProgressService service = new SimilarityProgressService();
        inject(service, "redisTemplate", redisWithStatus("task-fail", "processing"));
        inject(service, "taskReportsMapper", mapperReturning(failedReport("task-fail")));

        SimilarityProgressDto progress = service.getProgress("task-fail");

        assertNotNull(progress);
        assertEquals("failed", progress.getStatus());
        assertEquals("worker timeout", progress.getErrorMessage());
    }

    @SuppressWarnings("unchecked")
    private static RedisTemplate<String, Object> emptyRedis() {
        RedisTemplate<String, Object> redis = mock(RedisTemplate.class);
        HashOperations<String, Object, Object> hash = mock(HashOperations.class);
        when(redis.opsForHash()).thenReturn(hash);
        when(hash.entries(anyString())).thenReturn(Collections.emptyMap());
        return redis;
    }

    @SuppressWarnings("unchecked")
    private static RedisTemplate<String, Object> redisWithStatus(String taskId, String status) {
        RedisTemplate<String, Object> redis = mock(RedisTemplate.class);
        HashOperations<String, Object, Object> hash = mock(HashOperations.class);
        when(redis.opsForHash()).thenReturn(hash);
        when(hash.entries(anyString())).thenReturn(java.util.Map.of(
                "taskId", taskId,
                "status", status,
                "totalCount", "4",
                "processedCount", "1"
        ));
        return redis;
    }

    private static TaskReportsMapper mapperReturning(TaskReports report) {
        return (TaskReportsMapper) Proxy.newProxyInstance(
                TaskReportsMapper.class.getClassLoader(),
                new Class<?>[]{TaskReportsMapper.class},
                (proxy, method, args) -> {
                    if ("selectOne".equals(method.getName())) {
                        return report;
                    }
                    throw new UnsupportedOperationException(method.getName());
                });
    }

    private static TaskReports completedReport(String taskId) {
        TaskReports report = new TaskReports();
        report.setTaskId(taskId);
        report.setExecStatus("COMPLETED");
        report.setSampleCount(4);
        report.setCreateTime(new Date());
        report.setUpdateTime(new Date());
        return report;
    }

    private static TaskReports failedReport(String taskId) {
        TaskReports report = new TaskReports();
        report.setTaskId(taskId);
        report.setExecStatus("FAILED");
        report.setExecMessage("worker timeout");
        report.setSampleCount(4);
        report.setCreateTime(new Date());
        report.setUpdateTime(new Date());
        return report;
    }

    private static void inject(Object target, String fieldName, Object value) throws Exception {
        Field field = target.getClass().getDeclaredField(fieldName);
        field.setAccessible(true);
        field.set(target, value);
    }
}
