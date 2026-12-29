package io.charlie.web.modular.task.similarity.service;

import com.baomidou.dynamic.datasource.annotation.DS;
import io.charlie.web.modular.data.library.entity.DataLibrary;
import io.charlie.web.modular.data.library.mapper.DataLibraryMapper;
import io.charlie.web.utils.similarity.utils.TokenDetail;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.Objects;

/**
 * 在短事务内锁定样本行，只有源码版本未变化时才刷新 token，避免覆盖新提交写入的 token。
 */
@Service
@RequiredArgsConstructor
@DS("master")
public class DataLibraryTokenRefreshService {

    private final DataLibraryMapper dataLibraryMapper;

    @Transactional(rollbackFor = Exception.class)
    public boolean updateTokensIfSnapshotUnchanged(String libId, String expectedSubmitId,
                                                   String expectedLanguage, String expectedCode,
                                                   TokenDetail detail) {
        DataLibrary current = dataLibraryMapper.selectVersionByIdForUpdate(libId);
        if (current == null) {
            return false;
        }
        if (!Objects.equals(current.getSubmitId(), expectedSubmitId)
                || !Objects.equals(current.getLanguage(), expectedLanguage)
                || !Objects.equals(current.getCode(), expectedCode)) {
            return false;
        }

        DataLibrary patch = new DataLibrary();
        patch.setId(libId);
        patch.setCodeToken(detail.getTokens());
        patch.setCodeTokenName(detail.getTokenNames());
        patch.setCodeTokenTexts(detail.getTokenTexts());
        return dataLibraryMapper.updateById(patch) > 0;
    }
}
