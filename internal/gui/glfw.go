package gui

/*
typedef struct GLFWwindow GLFWwindow;
GLFWwindow *glfwGetCurrentContext(void);
void glfwIconifyWindow(GLFWwindow *window);
void glfwMaximizeWindow(GLFWwindow *window);
void glfwRestoreWindow(GLFWwindow *window);
int glfwGetWindowAttrib(GLFWwindow *window, int attrib);
enum { GLFW_MAXIMIZED = 0x00020008 };
*/
import "C"

// These call straight into the GLFW copy cimgui-go already links, the same
// way Equilotl drives its frameless title bar.
func minimizeWindow() {
	if w := C.glfwGetCurrentContext(); w != nil {
		C.glfwIconifyWindow(w)
	}
}

func maximizeWindow() {
	if w := C.glfwGetCurrentContext(); w != nil {
		C.glfwMaximizeWindow(w)
	}
}

func restoreWindow() {
	if w := C.glfwGetCurrentContext(); w != nil {
		C.glfwRestoreWindow(w)
	}
}

func isWindowMaximized() bool {
	w := C.glfwGetCurrentContext()
	return w != nil && C.glfwGetWindowAttrib(w, C.GLFW_MAXIMIZED) != 0
}
