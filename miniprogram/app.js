App({
  onLaunch() {
    const settings = wx.getStorageSync("knowledge_one_settings");
    if (!settings) {
      wx.setStorageSync("knowledge_one_settings", {
        baseUrl: "http://localhost:8080",
        apiKey: "",
        selectedKnowledgeBaseId: "",
        locale: "zh"
      });
    }
  }
});
