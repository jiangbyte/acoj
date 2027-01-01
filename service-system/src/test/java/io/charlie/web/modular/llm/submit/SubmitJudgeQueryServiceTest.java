package io.charlie.web.modular.llm.submit;

import io.charlie.web.modular.data.judgecase.entity.DataJudgeCase;
import io.charlie.web.modular.data.judgecase.mapper.DataJudgeCaseMapper;
import io.charlie.web.modular.data.submit.entity.DataSubmit;
import io.charlie.web.modular.data.submit.mapper.DataSubmitMapper;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.util.List;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class SubmitJudgeQueryServiceTest {

    @Mock
    private DataSubmitMapper dataSubmitMapper;
    @Mock
    private DataJudgeCaseMapper dataJudgeCaseMapper;

    private SubmitJudgeQueryService service;

    @BeforeEach
    void setUp() {
        service = new SubmitJudgeQueryService(dataSubmitMapper, dataJudgeCaseMapper);
    }

    @Test
    void ownerCanBindOwnSubmit() {
        when(dataSubmitMapper.selectById("sub-1")).thenReturn(ownSubmit());
        assertEquals("sub-1", service.bindOwnedSubmitId("sub-1", "user-1", "problem-1"));
    }

    @Test
    void otherUsersSubmitIsRejected() {
        when(dataSubmitMapper.selectById("sub-1")).thenReturn(ownSubmit());
        assertEquals("", service.bindOwnedSubmitId("sub-1", "user-2", "problem-1"));
        assertEquals(SubmitJudgeQueryService.NOT_OWNER,
                service.getSubmitCaseResults("sub-1", "user-2", "problem-1"));
    }

    @Test
    void problemMismatchIsRejected() {
        when(dataSubmitMapper.selectById("sub-1")).thenReturn(ownSubmit());
        assertEquals("", service.bindOwnedSubmitId("sub-1", "user-1", "problem-9"));
        assertEquals(SubmitJudgeQueryService.PROBLEM_MISMATCH,
                service.getSubmitJudgeSummary("sub-1", "user-1", "problem-9"));
    }

    @Test
    void unfinishedSubmitReturnsShortText() {
        DataSubmit submit = ownSubmit();
        submit.setIsFinish(false);
        when(dataSubmitMapper.selectById("sub-1")).thenReturn(submit);
        assertEquals(SubmitJudgeQueryService.NOT_FINISHED,
                service.getSubmitCaseResults("sub-1", "user-1", "problem-1"));
    }

    @Test
    void ownerCaseResultsHideHiddenAnswersAndCompareSamples() {
        when(dataSubmitMapper.selectById("sub-1")).thenReturn(ownSubmit());
        when(dataJudgeCaseMapper.selectList(any())).thenReturn(List.of(sampleCase(), hiddenCase()));

        String json = service.getSubmitCaseResults("sub-1", "user-1", "problem-1");

        assertTrue(json.contains("\"userOutput\""));
        assertTrue(json.contains("\"expectedOutput\""));
        assertTrue(json.contains("SAMPLE_USER_OUT"));
        assertTrue(json.contains("SAMPLE_EXPECTED"));
        assertFalse(json.contains("HIDDEN_INPUT"));
        assertFalse(json.contains("HIDDEN_USER_OUTPUT"));
        assertFalse(json.contains("HIDDEN_EXPECTED"));
        assertFalse(json.contains("inputData"));
        assertFalse(json.contains("outputData"));
    }

    @Test
    void missingSubmitIdReturnsShortText() {
        assertEquals(SubmitJudgeQueryService.NO_SUBMIT,
                service.getSubmitJudgeSummary("", "user-1", "problem-1"));
    }

    private static DataSubmit ownSubmit() {
        DataSubmit submit = new DataSubmit();
        submit.setId("sub-1");
        submit.setUserId("user-1");
        submit.setProblemId("problem-1");
        submit.setLanguage("JAVA");
        submit.setStatus("WRONG_ANSWER");
        submit.setIsFinish(true);
        submit.setMaxTime(new BigDecimal("20.00"));
        submit.setMaxMemory(new BigDecimal("2048.00"));
        submit.setMessage("Wrong Answer");
        return submit;
    }

    private static DataJudgeCase hiddenCase() {
        DataJudgeCase judgeCase = new DataJudgeCase();
        judgeCase.setCaseSign("case7");
        judgeCase.setIsSample(false);
        judgeCase.setStatus("WRONG_ANSWER");
        judgeCase.setInputData("HIDDEN_INPUT");
        judgeCase.setOutputData("HIDDEN_USER_OUTPUT");
        judgeCase.setExpectedOutput("HIDDEN_EXPECTED");
        return judgeCase;
    }

    private static DataJudgeCase sampleCase() {
        DataJudgeCase judgeCase = new DataJudgeCase();
        judgeCase.setCaseSign("case1");
        judgeCase.setIsSample(true);
        judgeCase.setStatus("WRONG_ANSWER");
        judgeCase.setOutputData("SAMPLE_USER_OUT");
        judgeCase.setExpectedOutput("SAMPLE_EXPECTED");
        return judgeCase;
    }
}
