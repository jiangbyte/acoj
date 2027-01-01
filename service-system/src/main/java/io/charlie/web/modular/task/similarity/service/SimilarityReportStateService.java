package io.charlie.web.modular.task.similarity.service;

import cn.hutool.core.util.StrUtil;
import com.baomidou.dynamic.datasource.annotation.DS;
import com.baomidou.mybatisplus.core.conditions.update.LambdaUpdateWrapper;
import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.task.similarity.enums.SimilarityExecStatus;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Propagation;
import org.springframework.transaction.annotation.Transactional;

/**
 * 报告终态写入：失败状态使用独立事务，避免随外层监听异常被回滚；
 * 已完成报告不会被迟到或重复结果覆盖。
 */
@Service
@RequiredArgsConstructor
@DS("master")
@Slf4j
public class SimilarityReportStateService {

    private final TaskReportsMapper taskReportsMapper;
    private final SimilarityProgressService progressService;

    @Transactional(propagation = Propagation.REQUIRES_NEW, rollbackFor = Exception.class)
    public boolean markFailed(String reportId, String taskId, String message) {
        if (StrUtil.isBlank(reportId)) {
            return false;
        }

        TaskReports failed = new TaskReports();
        failed.setExecStatus(SimilarityExecStatus.FAILED.getValue());
        failed.setExecMessage(abbreviate(StrUtil.blankToDefault(message, "Unknown error")));

        int updated = taskReportsMapper.update(
                failed,
                new LambdaUpdateWrapper<TaskReports>()
                        .eq(TaskReports::getId, reportId)
                        .in(TaskReports::getExecStatus,
                                SimilarityExecStatus.PENDING.getValue(),
                                SimilarityExecStatus.PROCESSING.getValue())
        );
        if (updated > 0 && StrUtil.isNotBlank(taskId)) {
            try {
                progressService.failProgress(taskId, failed.getExecMessage());
            } catch (Exception progressError) {
                log.error("同步失败进度时出错: reportId={}, taskId={}",
                        reportId, taskId, progressError);
            }
        }
        if (updated == 0) {
            log.info("报告已结束或不存在，忽略失败状态写入: reportId={}, taskId={}", reportId, taskId);
        }
        return updated > 0;
    }

    /**
     * 成功完成：允许从 PENDING/PROCESSING/FAILED 转入 COMPLETED。
     * 已完成报告忽略重复结果。
     */
    public boolean markCompleted(TaskReports completed) {
        if (completed == null || StrUtil.isBlank(completed.getId())) {
            return false;
        }
        completed.setExecStatus(SimilarityExecStatus.COMPLETED.getValue());
        if (completed.getExecMessage() == null) {
            completed.setExecMessage("");
        }
        int updated = taskReportsMapper.update(
                completed,
                new LambdaUpdateWrapper<TaskReports>()
                        .eq(TaskReports::getId, completed.getId())
                        .in(TaskReports::getExecStatus,
                                SimilarityExecStatus.PENDING.getValue(),
                                SimilarityExecStatus.PROCESSING.getValue(),
                                SimilarityExecStatus.FAILED.getValue())
        );
        if (updated == 0) {
            log.info("报告已完成或不存在，忽略重复完成写入: reportId={}", completed.getId());
        }
        return updated > 0;
    }

    private static String abbreviate(String message) {
        if (message == null) {
            return null;
        }
        return message.length() <= 500 ? message : message.substring(0, 500);
    }
}
