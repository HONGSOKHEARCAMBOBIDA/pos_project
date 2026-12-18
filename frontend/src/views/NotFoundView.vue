<template>
  <div class="notfound">
    <section class="panel notfound__box">
      <div class="panel__title"><span>404 - Page not found</span></div>
      <div class="panel__body">
        <p>The page you asked for does not exist.</p>
        <RouterLink to="/">
          <el-button size="small" type="primary">Back to Dashboard</el-button>
        </RouterLink>
      </div>
    </section>
  </div>
</template>

<style scoped>
.notfound { display: flex; justify-content: center; padding: 40px 10px; }
.notfound__box { width: 100%; max-width: 360px; }
p { margin: 0 0 10px; }
</style>
