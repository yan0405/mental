<script lang="ts">
export default {}
</script>

<style lang="scss">
@import './uni.scss';

page,
view,
text,
button,
input,
textarea {
  box-sizing: border-box;
}

page {
  min-height: 100%;
  background: #f4f7ff;
  color: #172033;
  font-family:
    -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC',
    'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
}

/* #ifdef H5 */
html,
body {
  min-height: 100%;
  background: #e9f1fb;
}

uni-app {
  min-height: 100vh;
  background: #f4f7ff;
  box-shadow: 0 20rpx 80rpx rgba(45, 82, 135, 0.12);
}
/* #endif */

button {
  padding: 0;
  margin: 0;
  line-height: 1;
  background: transparent;
  border: 0;
}

button::after {
  border: 0;
}
</style>
