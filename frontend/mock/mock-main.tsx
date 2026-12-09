// 渲染取证入口：先安装 mock 桥再加载应用，保证应用首次挂载时 window.mygo 已就绪。
import { installMock } from "./mygo-mock";

installMock();
void import("../src/main");
