package io.charlie.web.modular.task.similarity.service.impl;

import cn.hutool.core.bean.BeanUtil;
import cn.hutool.core.util.IdUtil;
import cn.hutool.core.util.ObjectUtil;
import cn.hutool.core.util.StrUtil;
import io.charlie.cores.exception.BusinessException;
import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.param.BatchLibraryQueryParam;
import io.charlie.web.modular.data.library.service.DataLibraryService;
import io.charlie.web.modular.data.problem.entity.DataProblem;
import io.charlie.web.modular.data.problem.mapper.DataProblemMapper;
import io.charlie.web.modular.data.reports.entity.TaskReports;
import io.charlie.web.modular.data.reports.mapper.TaskReportsMapper;
import io.charlie.web.modular.task.similarity.dto.SimilaritySubmitDto;
import io.charlie.web.modular.task.similarity.enums.SimilarityExecStatus;
import io.charlie.web.modular.task.similarity.handle.SimilarityHandleMessage;
import io.charlie.web.modular.task.similarity.service.DataLibraryTokenRefreshService;
import io.charlie.web.modular.task.similarity.service.SimilarityProgressService;
import io.charlie.web.modular.task.similarity.service.SimilarityReportStateService;
import io.charlie.web.modular.task.similarity.service.SimilarityService;
import io.charlie.web.utils.similarity.utils.CodeTokenUtil;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Objects;

/**
 * @author ZhangJiangHu
 * @version v1.0
 * @date 26/09/2025
 * @description 题目相似度
 */
@Service
@RequiredArgsConstructor
@Slf4j
public class SimilarityServiceImpl implements SimilarityService {
    private final SimilarityHandleMessage batchSimilarityHandleMessage;

    private final DataLibraryService dataLibraryService;
    private final DataProblemMapper dataProblemMapper;
    private final CodeTokenUtil codeTokenUtil;
    private final DataLibraryTokenRefreshService tokenRefreshService;

    private final TaskReportsMapper taskReportsMapper;
    private final SimilarityProgressService progressService;
    private final SimilarityReportStateService reportStateService;

    @Override
    public String batch(BatchLibraryQueryParam batchSimilarityParam) {
        // 1. 取有效样本；不足 2 条无法两两对比，直接拒绝避免空转报告
        List<String> list = dataLibraryService.libraryIds(batchSimilarityParam);
        if (ObjectUtil.isEmpty(list) || list.size() < 2) {
            throw new BusinessException("Need at least 2 valid submissions with code tokens");
        }

        DataProblem dataProblem = dataProblemMapper.selectById(batchSimilarityParam.getProblemId());
        if (dataProblem == null) {
            throw new BusinessException("Problem not found");
        }

        String taskId = IdUtil.objectId();

        // 2. 固定 GST 参数；写入 PENDING 报告
        Integer minMatchLength = batchSimilarityParam.getMinMatchLength();
        if (minMatchLength == null || minMatchLength < 1) {
            minMatchLength = 8;
        }

        String moduleType = StrUtil.blankToDefault(batchSimilarityParam.getModuleType(), "SET");
        int pairCount = list.size() * (list.size() - 1) / 2;

        TaskReports taskReports = new TaskReports();
        taskReports.setTaskId(taskId);
        taskReports.setModuleId(batchSimilarityParam.getModuleId());
        taskReports.setProblemId(batchSimilarityParam.getProblemId());
        taskReports.setSampleCount(0);
        taskReports.setModuleType(moduleType);
        taskReports.setThreshold(dataProblem.getThreshold());
        taskReports.setMinMatchLength(minMatchLength);
        taskReports.setExecStatus(SimilarityExecStatus.PENDING.getValue());
        taskReports.setExecMessage(null);

        taskReportsMapper.insert(taskReports);

        try {
            // 3. 比对前按当前规则重算样本 token
            refreshLibraryTokens(list);

            // 4. 发 MQ 前标记 PROCESSING，并初始化 Redis 进度（组合对数）
            taskReports.setExecStatus(SimilarityExecStatus.PROCESSING.getValue());
            taskReportsMapper.updateById(taskReports);
            progressService.initProgress(taskId, pairCount);

            log.info("开始处理任务: {}, samples={}, pairs={}, minMatchLength={}",
                    taskId, list.size(), pairCount, minMatchLength);

            SimilaritySubmitDto batchSimilaritySubmitDto = BeanUtil.toBean(batchSimilarityParam, SimilaritySubmitDto.class);
            batchSimilaritySubmitDto.setReportId(taskReports.getId());
            batchSimilaritySubmitDto.setTaskId(taskId);
            batchSimilaritySubmitDto.setLibIds(list);
            batchSimilaritySubmitDto.setMinMatchLength(minMatchLength);
            batchSimilaritySubmitDto.setThreshold(dataProblem.getThreshold());
            batchSimilaritySubmitDto.setTaskType(Boolean.TRUE);

            batchSimilarityHandleMessage.sendSimilarity(batchSimilaritySubmitDto);

            return taskReports.getId();
        } catch (RuntimeException e) {
            try {
                reportStateService.markFailed(taskReports.getId(), taskId, e.getMessage());
            } catch (Exception markError) {
                log.error("标记批量克隆任务失败状态时出错, taskId={}", taskId, markError);
            }
            throw e;
        }
    }

    /**
     * 比对前按当前规则重算样本 token，并只更新有变化的行。
     */
    private void refreshLibraryTokens(List<String> libIds) {
        // 1. 没有样本就不查库
        if (ObjectUtil.isEmpty(libIds)) {
            return;
        }
        List<DataLibrary> libraries = dataLibraryService.listByIds(libIds);
        if (ObjectUtil.isEmpty(libraries)) {
            return;
        }
        // 2. 逐条分词；分词失败或结果为空时保留原 token，避免把可比对样本写成空序列
        for (DataLibrary library : libraries) {
            if (library == null || StrUtil.isBlank(library.getId())
                    || StrUtil.isBlank(library.getLanguage()) || library.getCode() == null) {
                continue;
            }
            TokenDetail detail;
            try {
                detail = codeTokenUtil.getCodeTokensDetail(
                        library.getLanguage().toLowerCase(), library.getCode());
            } catch (Exception e) {
                log.error("样本分词失败，保留原 token, libId={}", library.getId(), e);
                continue;
            }
            if (detail == null || ObjectUtil.isEmpty(detail.getTokens())) {
                if (StrUtil.isNotBlank(library.getCode())) {
                    log.warn("样本分词结果为空，保留原 token, libId={}", library.getId());
                }
                continue;
            }
            if (Objects.equals(library.getCodeToken(), detail.getTokens())
                    && Objects.equals(library.getCodeTokenName(), detail.getTokenNames())
                    && Objects.equals(library.getCodeTokenTexts(), detail.getTokenTexts())) {
                continue;
            }

            boolean refreshed = tokenRefreshService.updateTokensIfSnapshotUnchanged(
                    library.getId(),
                    library.getSubmitId(),
                    library.getLanguage(),
                    library.getCode(),
                    detail
            );
            if (!refreshed) {
                log.info("样本在 token 刷新期间已更新，跳过旧快照回写, libId={}", library.getId());
            }
        }
    }

}
