package io.charlie.web.modular.task.similarity.service;

import com.baomidou.mybatisplus.core.conditions.query.LambdaQueryWrapper;
import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.task.similarity.dto.SimilarityProgressDto;
import io.charlie.web.modular.task.similarity.enums.SimilarityExecStatus;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.data.redis.connection.ReturnType;
import org.springframework.data.redis.core.RedisCallback;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.data.redis.serializer.RedisSerializer;
import org.springframework.stereotype.Component;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Date;
import java.util.List;
import java.util.Map;

@Slf4j
@Component
public class SimilarityProgressService {

    @Autowired
    private RedisTemplate<String, Object> redisTemplate;

    @Autowired
    private TaskReportsMapper taskReportsMapper;
    
    private static final String PROGRESS_KEY_PREFIX = "similarity:progress:";
    private static final long EXPIRE_TIME = 24 * 60 * 60; // 24小时

    private static final byte[] INIT_SCRIPT = """
            redis.call('DEL', KEYS[1])
            redis.call('HSET', KEYS[1],
              'taskId', ARGV[1],
              'totalCount', ARGV[2],
              'processedCount', ARGV[3],
              'status', ARGV[4],
              'startTime', ARGV[5],
              'updateTime', ARGV[5],
              'currentStep', ARGV[6])
            redis.call('EXPIRE', KEYS[1], ARGV[7])
            return 1
            """.getBytes(StandardCharsets.UTF_8);

    private static final byte[] UPDATE_SCRIPT = """
            local current = redis.call('HGET', KEYS[1], 'status')
            if not current or current ~= ARGV[1] then return 0 end
            local i = 2
            while i <= #ARGV do
              redis.call('HSET', KEYS[1], ARGV[i], ARGV[i + 1])
              i = i + 2
            end
            return 1
            """.getBytes(StandardCharsets.UTF_8);

    private static final byte[] COMPLETE_SCRIPT = """
            local current = redis.call('HGET', KEYS[1], 'status')
            if not current or (current ~= ARGV[1] and current ~= ARGV[3]) then return 0 end
            redis.call('HSET', KEYS[1],
              'status', ARGV[2],
              'endTime', ARGV[4],
              'updateTime', ARGV[4])
            local total = redis.call('HGET', KEYS[1], 'totalCount')
            if total then
              redis.call('HSET', KEYS[1], 'processedCount', total)
            end
            return 1
            """.getBytes(StandardCharsets.UTF_8);

    private static final byte[] FAIL_SCRIPT = """
            local current = redis.call('HGET', KEYS[1], 'status')
            if not current or (current ~= ARGV[1] and current ~= ARGV[5]) then return 0 end
            redis.call('HSET', KEYS[1],
              'status', ARGV[2],
              'errorMessage', ARGV[3],
              'endTime', ARGV[4],
              'updateTime', ARGV[4])
            return 1
            """.getBytes(StandardCharsets.UTF_8);
    
    /**
     * 初始化进度
     */
    public void initProgress(String taskId, int totalCount) {
        log.info("初始化进度: {}", taskId);
        String key = getProgressKey(taskId);
        long now = System.currentTimeMillis();
        List<byte[]> args = new ArrayList<>();
        args.add(serializeValue(taskId));
        args.add(serializeValue(totalCount));
        args.add(serializeValue(0));
        args.add(serializeValue("processing")); // processing, completed, failed
        args.add(serializeValue(now));
        args.add(serializeValue("开始处理"));
        args.add(raw(String.valueOf(EXPIRE_TIME)));
        executeScript(INIT_SCRIPT, key, args);
    }
    
    /**
     * 更新进度
     */
    public void updateProgress(String taskId, int processedCount, String currentStep) {
        String key = getProgressKey(taskId);
        List<byte[]> args = new ArrayList<>();
        args.add(serializeValue("processing"));
        args.add(raw("processedCount"));
        args.add(serializeValue(processedCount));
        args.add(raw("currentStep"));
        args.add(serializeValue(currentStep));
        args.add(raw("updateTime"));
        args.add(serializeValue(System.currentTimeMillis()));
        executeScript(UPDATE_SCRIPT, key, args);
    }
    
    /**
     * 完成进度
     */
    public void completeProgress(String taskId) {
        String key = getProgressKey(taskId);
        List<byte[]> args = new ArrayList<>();
        args.add(serializeValue("processing"));
        args.add(serializeValue("completed"));
        args.add(serializeValue("failed"));
        args.add(serializeValue(System.currentTimeMillis()));
        executeScript(COMPLETE_SCRIPT, key, args);
    }
    
    /**
     * 失败进度
     */
    public void failProgress(String taskId, String errorMessage) {
        String key = getProgressKey(taskId);
        List<byte[]> args = new ArrayList<>();
        args.add(serializeValue("processing"));
        args.add(serializeValue("failed"));
        args.add(serializeValue(errorMessage));
        args.add(serializeValue(System.currentTimeMillis()));
        args.add(serializeValue("failed"));
        executeScript(FAIL_SCRIPT, key, args);
    }
    
    /**
     * 查询进度。Redis 缺失、解析失败，或仍显示 processing 时，用报告终态兜底。
     */
    public SimilarityProgressDto getProgress(String taskId) {
        log.info("查询进度: {}", taskId);
        SimilarityProgressDto redisProgress = readRedisProgress(taskId);
        if (redisProgress != null && isTerminalProgress(redisProgress.getStatus())) {
            return redisProgress;
        }

        TaskReports report = findLatestReport(taskId);
        if (report != null && isTerminalReport(report.getExecStatus())) {
            return fromReport(taskId, report, redisProgress);
        }
        if (redisProgress != null) {
            return redisProgress;
        }
        if (report != null) {
            return fromReport(taskId, report, null);
        }
        return null;
    }

    private SimilarityProgressDto readRedisProgress(String taskId) {
        try {
            String key = getProgressKey(taskId);
            Map<Object, Object> progressMap = redisTemplate.opsForHash().entries(key);
            if (progressMap == null || progressMap.isEmpty()) {
                return null;
            }

            SimilarityProgressDto progress = new SimilarityProgressDto();
            progress.setTaskId(asString(progressMap.get("taskId"), taskId));
            progress.setTotalCount(parseInt(progressMap.get("totalCount")));
            progress.setProcessedCount(parseInt(progressMap.get("processedCount")));
            progress.setStatus(asString(progressMap.get("status"), null));
            progress.setCurrentStep(asString(progressMap.get("currentStep"), null));
            progress.setProgress(calculateProgress(progress.getProcessedCount(), progress.getTotalCount()));

            Date startTime = parseDate(progressMap.get("startTime"));
            if (startTime != null) {
                progress.setStartTime(startTime);
            }
            Date endTime = parseDate(progressMap.get("endTime"));
            if (endTime != null) {
                progress.setEndTime(endTime);
            }
            String errorMessage = asString(progressMap.get("errorMessage"), null);
            if (errorMessage != null) {
                progress.setErrorMessage(errorMessage);
            }
            return progress;
        } catch (Exception e) {
            log.warn("读取 Redis 进度失败，改用报告状态兜底: taskId={}", taskId, e);
            return null;
        }
    }

    private TaskReports findLatestReport(String taskId) {
        if (taskReportsMapper == null || taskId == null || taskId.isBlank()) {
            return null;
        }
        try {
            return taskReportsMapper.selectOne(new LambdaQueryWrapper<TaskReports>()
                    .eq(TaskReports::getTaskId, taskId)
                    .orderByDesc(TaskReports::getCreateTime)
                    .last("LIMIT 1"));
        } catch (Exception e) {
            log.warn("按 taskId 查询报告失败: {}", taskId, e);
            return null;
        }
    }

    private SimilarityProgressDto fromReport(String taskId, TaskReports report, SimilarityProgressDto redisProgress) {
        SimilarityProgressDto progress = redisProgress != null ? redisProgress : new SimilarityProgressDto();
        progress.setTaskId(taskId);
        if (progress.getTotalCount() == null || progress.getTotalCount() == 0) {
            progress.setTotalCount(report.getSampleCount() == null ? 0 : report.getSampleCount());
        }

        String execStatus = report.getExecStatus();
        if (SimilarityExecStatus.COMPLETED.getValue().equals(execStatus)) {
            progress.setStatus("completed");
            progress.setCurrentStep("处理完成");
            if (progress.getTotalCount() != null) {
                progress.setProcessedCount(progress.getTotalCount());
            }
            progress.setProgress(100.0);
        } else if (SimilarityExecStatus.FAILED.getValue().equals(execStatus)) {
            progress.setStatus("failed");
            progress.setCurrentStep("处理失败");
            progress.setErrorMessage(report.getExecMessage());
            progress.setProgress(calculateProgress(
                    progress.getProcessedCount() == null ? 0 : progress.getProcessedCount(),
                    progress.getTotalCount() == null ? 0 : progress.getTotalCount()));
        } else {
            progress.setStatus("processing");
            if (progress.getCurrentStep() == null) {
                progress.setCurrentStep("处理中");
            }
            progress.setProgress(calculateProgress(
                    progress.getProcessedCount() == null ? 0 : progress.getProcessedCount(),
                    progress.getTotalCount() == null ? 0 : progress.getTotalCount()));
        }

        if (progress.getStartTime() == null && report.getCreateTime() != null) {
            progress.setStartTime(report.getCreateTime());
        }
        if (progress.getEndTime() == null && isTerminalReport(execStatus) && report.getUpdateTime() != null) {
            progress.setEndTime(report.getUpdateTime());
        }
        return progress;
    }

    private static boolean isTerminalProgress(String status) {
        return "completed".equalsIgnoreCase(status) || "failed".equalsIgnoreCase(status);
    }

    private static boolean isTerminalReport(String execStatus) {
        return SimilarityExecStatus.COMPLETED.getValue().equals(execStatus)
                || SimilarityExecStatus.FAILED.getValue().equals(execStatus);
    }

    private Long executeScript(byte[] script, String key, List<byte[]> args) {
        byte[] keyBytes = redisTemplate.getStringSerializer().serialize(key);
        byte[][] keysAndArgs = new byte[args.size() + 1][];
        keysAndArgs[0] = keyBytes;
        for (int i = 0; i < args.size(); i++) {
            keysAndArgs[i + 1] = args.get(i);
        }
        return redisTemplate.execute((RedisCallback<Long>) connection ->
                connection.eval(script, ReturnType.INTEGER, 1, keysAndArgs));
    }

    private static byte[] raw(String value) {
        return value.getBytes(StandardCharsets.UTF_8);
    }

    @SuppressWarnings("unchecked")
    private byte[] serializeValue(Object value) {
        RedisSerializer<Object> serializer =
                (RedisSerializer<Object>) redisTemplate.getHashValueSerializer();
        return serializer.serialize(value);
    }

    private static int parseInt(Object value) {
        if (value == null) {
            return 0;
        }
        return Integer.parseInt(value.toString());
    }

    private static String asString(Object value, String fallback) {
        if (value == null) {
            return fallback;
        }
        String text = value.toString();
        if (text.length() >= 2 && text.startsWith("\"") && text.endsWith("\"")) {
            text = text.substring(1, text.length() - 1);
        }
        return text;
    }

    private static Date parseDate(Object value) {
        if (value == null) {
            return null;
        }
        try {
            return new Date(Long.parseLong(value.toString()));
        } catch (NumberFormatException e) {
            return null;
        }
    }
    
    private String getProgressKey(String taskId) {
        return PROGRESS_KEY_PREFIX + taskId;
    }
    
    private double calculateProgress(int processed, int total) {
        if (total == 0) return 0;
        return Math.round((processed * 100.0 / total) * 100.0) / 100.0;
    }
}
