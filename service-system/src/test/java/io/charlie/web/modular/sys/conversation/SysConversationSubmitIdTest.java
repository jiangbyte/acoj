package io.charlie.web.modular.sys.conversation;

import cn.hutool.core.bean.BeanUtil;
import io.charlie.web.modular.llm.param.ChatRequest;
import io.charlie.web.modular.sys.conversation.entity.SysConversation;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

class SysConversationSubmitIdTest {

    @Test
    void chatRequestCopiesSubmitIdOntoConversationRow() {
        ChatRequest request = new ChatRequest();
        request.setConversationId("conv-1");
        request.setProblemId("problem-1");
        request.setSubmitId("sub-1");
        request.setMessageContent("why WA?");

        SysConversation row = BeanUtil.toBean(request, SysConversation.class);

        assertEquals("sub-1", row.getSubmitId());
        assertEquals("conv-1", row.getConversationId());
        assertEquals("problem-1", row.getProblemId());
    }

    @Test
    void promptMapIncludesSubmitId() {
        ChatRequest request = new ChatRequest();
        request.setSubmitId("sub-1");
        assertEquals("sub-1", request.toMap().get("submitId"));
        assertTrue(request.toMapExcludeNull().containsKey("submitId"));
    }
}
