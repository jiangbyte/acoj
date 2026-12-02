<script setup lang="ts">
/**
 * 门户首页：OJ 产品落地页。
 * Hero + 交错 section（题库 / 评测 / 训练）+ 快捷入口。
 */
import { useRouter } from 'vue-router'

import imgProblems from '@/assets/images/home/problems.jpg'
import imgStatusDetail from '@/assets/images/home/status-detail.jpg'
import imgSubmit from '@/assets/images/home/submit.jpg'

defineOptions({ name: 'PortalHome' })

const router = useRouter()

const sections = [
  {
    key: 'problems',
    title: '丰富题库',
    subtitle: '分类 · 标签 · 难度筛选',
    desc: '按分类与标签浏览题目，题面支持 Markdown / HTML；样例清晰，难度从入门到 NOI 分级，方便按目标刷题。',
    image: imgProblems,
    tone: '#1677ff',
    reverse: false,
  },
  {
    key: 'judge',
    title: '在线提交',
    subtitle: '多语言编辑器 · 沙箱评测',
    desc: '左右分栏读题与写代码，支持 C++ / Go / Python 等；测点独立计时计内存，提交后即可查看结果。',
    image: imgSubmit,
    tone: '#13c2c2',
    reverse: true,
  },
  {
    key: 'practice',
    title: '评测详情',
    subtitle: '结果 · 资源占用 · 源码复盘',
    desc: '查看 Accepted / WA 等结论、时间内存与测点统计，对照源码复盘；也能回到题面继续改。',
    image: imgStatusDetail,
    tone: '#52c41a',
    reverse: false,
  },
]

function go(path: string) {
  router.push(path)
}
</script>

<template>
  <div class="home-page">
    <section class="hero-band">
      <div class="hero">
        <div class="hero-badge">
          <IconParkFire :size="14" style="margin-right: 4px" />
          在线评测
        </div>
        <h1 class="hero-title">ACOJ</h1>
        <h2 class="hero-subtitle">选一道题，写完就交，马上出结果</h2>
        <p class="hero-desc">
          从入门到提高，按分类和标签找题；提交后立刻看到对错与耗时。<br />
          先随便看看也行，注册登录后就可以开始刷题了。
        </p>
        <div class="hero-actions">
          <AButton type="primary" size="large" @click="go('/problems')">
            <template #icon><IconParkRight :size="16" /></template>
            开始刷题
          </AButton>
          <AButton size="large" @click="go('/register')">注册账号</AButton>
        </div>
      </div>
    </section>

    <section
      v-for="(item, index) in sections"
      :key="item.key"
      class="feature-band"
      :class="{ white: index % 2 === 0 }"
    >
      <div class="feature-section" :class="{ reverse: item.reverse }">
        <div class="section-visual">
          <div class="visual-frame">
            <img :src="item.image" :alt="item.title" class="visual-img" />
          </div>
        </div>
        <div class="section-content">
          <h3 class="section-title">{{ item.title }}</h3>
          <div class="section-accent" :style="{ background: item.tone }" />
          <div class="section-subtitle">{{ item.subtitle }}</div>
          <p class="section-desc">{{ item.desc }}</p>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped lang="less">
.home-page {
  display: flex;
  width: 100%;
  max-width: 100%;
  min-width: 0;
  flex-direction: column;
  gap: 0;
  padding: 0;
  overflow-x: clip;
}

.hero-band {
  width: 100%;
  background: #fff;
}

.feature-band {
  width: 100%;

  &.white {
    background: #fff;
  }
}

.hero {
  display: flex;
  box-sizing: border-box;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 48px 32px 64px;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
}

.hero-badge {
  display: inline-flex;
  align-items: center;
  padding: 6px 14px;
  margin-bottom: 28px;
  border-radius: 999px;
  background: rgba(22, 119, 255, 0.06);
  border: 1px solid rgba(22, 119, 255, 0.12);
  font-size: 13px;
  font-weight: 500;
  color: #1677ff;
}

.hero-title {
  margin: 0 0 16px;
  font-size: 48px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -1px;
  color: #1677ff;
}

.hero-subtitle {
  margin: 0 0 20px;
  font-size: 24px;
  font-weight: 600;
  line-height: 1.3;
  color: #1e293b;
}

.hero-desc {
  margin: 0 0 36px;
  font-size: 16px;
  line-height: 1.8;
  color: #64748b;
}

.hero-actions {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  justify-content: center;

  :deep(.ant-btn) {
    height: 40px;
    padding: 0 24px;
    font-size: 15px;
  }
}

.feature-section {
  display: grid;
  box-sizing: border-box;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 64px;
  align-items: center;
  padding: 64px 32px;
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;

  &.reverse {
    .section-visual {
      order: 2;
    }

    .section-content {
      order: 1;
    }
  }
}

.section-visual {
  display: flex;
  justify-content: center;
}

.visual-frame {
  display: flex;
  justify-content: center;
  width: 100%;
}

.visual-img {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: 12px;
  border: 1px solid rgba(0, 0, 0, 0.06);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.06);
}

.section-content {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
}

.section-title {
  margin: 0;
  font-size: 32px;
  font-weight: 700;
  color: #1e293b;
  line-height: 1.2;
}

.section-accent {
  width: 48px;
  height: 4px;
  border-radius: 2px;
}

.section-subtitle {
  font-size: 17px;
  font-weight: 600;
  color: #475569;
}

.section-desc {
  margin: 0;
  font-size: 15px;
  line-height: 1.8;
  color: #64748b;
  max-width: 480px;
}

@media (max-width: 900px) {
  .feature-section {
    grid-template-columns: 1fr;
    gap: 32px;
    padding: 48px 24px;

    &.reverse {
      .section-visual {
        order: 0;
      }

      .section-content {
        order: 1;
      }
    }
  }

  .section-content {
    align-items: center;
    text-align: center;
  }
}

@media (max-width: 640px) {
  .hero {
    padding: 32px 16px 40px;
  }

  .hero-title {
    font-size: 32px;
  }

  .hero-subtitle {
    font-size: 18px;
  }

  .hero-desc {
    font-size: 14px;
    margin-bottom: 28px;
  }

  .hero-actions {
    gap: 12px;

    :deep(.ant-btn) {
      height: 36px;
      padding: 0 20px;
      font-size: 14px;
    }
  }

  .section-title {
    font-size: 24px;
  }

  .section-subtitle {
    font-size: 15px;
  }

  .section-desc {
    font-size: 14px;
  }
}
</style>
