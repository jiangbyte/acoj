package io.charlie.web.modular.task.library.handle;

import cn.hutool.core.util.StrUtil;
import com.baomidou.dynamic.datasource.annotation.DS;
import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.mapper.DataLibraryMapper;
import io.charlie.web.modular.data.submit.entity.DataSubmit;
import io.charlie.web.modular.data.submit.mapper.DataSubmitMapper;
import io.charlie.web.modular.task.library.dto.Library;
import io.charlie.web.modular.task.library.mq.LibraryQueueProperties;
import io.charlie.web.utils.similarity.utils.CodeTokenUtil;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.amqp.rabbit.annotation.RabbitListener;
import org.springframework.amqp.rabbit.core.RabbitTemplate;
import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Transactional;

import java.util.Date;

/**
 * @author ZhangJiangHu
 * @version v1.0
 * @date 30/10/2025
 * @description 样本库消息处理（主库 upsert，按 module_type/module_id 隔离）
 */
@Slf4j
@Component
@RequiredArgsConstructor
public class LibraryHandleMessage {
    private final RabbitTemplate rabbitTemplate;
    private final LibraryQueueProperties libraryQueueProperties;
    private final DataLibraryMapper dataLibraryMapper;
    private final DataSubmitMapper dataSubmitMapper;

    private final CodeTokenUtil codeTokenUtil;

    public void sendLibrary(Library dataSubmit) {
        rabbitTemplate.convertAndSend(
                libraryQueueProperties.getCommon().getExchange(),
                libraryQueueProperties.getCommon().getRoutingKey(),
                dataSubmit
        );
        log.debug("发送样本库消息成功");
    }

    @DS("master")
    @Transactional(rollbackFor = Exception.class)
    @RabbitListener(queues = "${system.mq.library.common.queue}", concurrency = "1")
    public void receiveJudge(Library submit) {
        try {
            processLibraryRecord(submit);
            log.debug("样本库处理完成, userId: {}, problemId: {}, moduleType: {}, moduleId: {}",
                    submit.getUserId(), submit.getProblemId(), submit.getModuleType(), submit.getModuleId());
        } catch (Exception e) {
            log.error("处理样本库失败, userId: {}, problemId: {}, submitId: {}, moduleType: {}, moduleId: {}",
                    submit.getUserId(), submit.getProblemId(), submit.getSubmitId(),
                    submit.getModuleType(), submit.getModuleId(), e);
            throw new RuntimeException("处理样本库失败", e);
        }
    }

    /**
     * 依赖唯一索引 uk_user_module_problem_lang。
     * 只保留更新的提交；旧消息后到时跳过，避免覆盖新 AC。
     */
    public void processLibraryRecord(Library submit) {
        if (StrUtil.isBlank(submit.getModuleType()) || StrUtil.isBlank(submit.getModuleId())
                || StrUtil.isBlank(submit.getUserId()) || StrUtil.isBlank(submit.getProblemId())
                || StrUtil.isBlank(submit.getLanguage()) || StrUtil.isBlank(submit.getCode())) {
            throw new IllegalArgumentException(
                    "样本库缺少必要字段(moduleType/moduleId/userId/problemId/language/code)");
        }

        TokenDetail tokensDetail = codeTokenUtil.getCodeTokensDetail(
                submit.getLanguage().toLowerCase(), submit.getCode()
        );
        if (tokensDetail == null || tokensDetail.getTokens() == null || tokensDetail.getTokens().isEmpty()) {
            log.warn("样本分词结果为空，写入后不会进入相似度比对, userId={}, problemId={}, language={}",
                    submit.getUserId(), submit.getProblemId(), submit.getLanguage());
        }
        Date submitTime = resolveSubmitTime(submit);
        int codeLength = submit.getCode().length();

        DataLibrary current = dataLibraryMapper.selectByBusinessKeyForUpdate(
                submit.getUserId(),
                submit.getModuleType(),
                submit.getModuleId(),
                submit.getProblemId(),
                submit.getLanguage()
        );
        if (current != null) {
            applyIfNewer(submit, tokensDetail, codeLength, submitTime, current);
            return;
        }

        DataLibrary library = new DataLibrary();
        library.setUserId(submit.getUserId());
        library.setModuleType(submit.getModuleType());
        library.setModuleId(submit.getModuleId());
        library.setProblemId(submit.getProblemId());
        library.setLanguage(submit.getLanguage());
        library.setSubmitId(submit.getSubmitId());
        library.setSubmitTime(submitTime != null ? submitTime : new Date());
        library.setCode(submit.getCode());
        library.setCodeLength(codeLength);
        library.setCodeToken(tokensDetail == null ? null : tokensDetail.getTokens());
        library.setCodeTokenName(tokensDetail == null ? null : tokensDetail.getTokenNames());
        library.setCodeTokenTexts(tokensDetail == null ? null : tokensDetail.getTokenTexts());
        library.setAccessCount(0);

        try {
            dataLibraryMapper.insert(library);
        } catch (Exception e) {
            if (isDuplicateKeyException(e)) {
                DataLibrary raced = dataLibraryMapper.selectByBusinessKeyForUpdate(
                        submit.getUserId(),
                        submit.getModuleType(),
                        submit.getModuleId(),
                        submit.getProblemId(),
                        submit.getLanguage()
                );
                if (raced == null) {
                    throw new IllegalStateException("样本库撞 UK 后仍无法读取: userId="
                            + submit.getUserId() + ", moduleType=" + submit.getModuleType()
                            + ", moduleId=" + submit.getModuleId());
                }
                applyIfNewer(submit, tokensDetail, codeLength, submitTime, raced);
            } else {
                throw e;
            }
        }
    }

    private void applyIfNewer(Library submit, TokenDetail tokensDetail, int codeLength,
                              Date submitTime, DataLibrary current) {
        boolean deleted = Boolean.TRUE.equals(current.getDeleted());
        if (!LibrarySubmitOrder.incomingShouldReplace(
                current.getSubmitTime(), current.getSubmitId(), submitTime, submit.getSubmitId())) {
            log.info("忽略较旧的样本库消息, userId={}, problemId={}, language={}, incomingSubmitId={}, currentSubmitId={}",
                    submit.getUserId(), submit.getProblemId(), submit.getLanguage(),
                    submit.getSubmitId(), current.getSubmitId());
            return;
        }
        if (deleted) {
            dataLibraryMapper.reviveByBusinessKey(
                    submit.getUserId(),
                    submit.getModuleType(),
                    submit.getModuleId(),
                    submit.getProblemId(),
                    submit.getLanguage()
            );
        }
        int updated = updateById(current.getId(), submit, tokensDetail, codeLength, submitTime);
        if (updated <= 0) {
            throw new IllegalStateException("样本库更新失败: id=" + current.getId());
        }
    }

    private int updateById(String id, Library submit, TokenDetail tokensDetail, int codeLength, Date submitTime) {
        DataLibrary patch = new DataLibrary();
        patch.setId(id);
        patch.setSubmitId(submit.getSubmitId());
        patch.setSubmitTime(submitTime != null ? submitTime : new Date());
        patch.setCode(submit.getCode());
        patch.setCodeLength(codeLength);
        if (tokensDetail != null) {
            patch.setCodeToken(tokensDetail.getTokens());
            patch.setCodeTokenName(tokensDetail.getTokenNames());
            patch.setCodeTokenTexts(tokensDetail.getTokenTexts());
        }
        patch.setAccessCount(0);
        return dataLibraryMapper.updateById(patch);
    }

    private Date resolveSubmitTime(Library submit) {
        if (StrUtil.isBlank(submit.getSubmitId())) {
            log.warn("样本库消息缺少 submitId, userId={}, problemId={}", submit.getUserId(), submit.getProblemId());
            return null;
        }
        DataSubmit record = dataSubmitMapper.selectById(submit.getSubmitId());
        if (record == null || record.getCreateTime() == null) {
            log.warn("样本库找不到提交时间, submitId={}", submit.getSubmitId());
            return null;
        }
        return record.getCreateTime();
    }

    private boolean isDuplicateKeyException(Exception e) {
        Throwable cur = e;
        while (cur != null) {
            String message = cur.getMessage();
            if (message != null && (message.contains("Duplicate entry") || message.contains("1062"))) {
                return true;
            }
            cur = cur.getCause();
        }
        return false;
    }
}
