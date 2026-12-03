//go:build !windows

package mobilegles

import "github.com/ebitengine/purego"

func doInit() error {
	var err error

	// Try GLES first (for Android/mobile)
	libEGL, err = purego.Dlopen("libEGL.so", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		libEGL, err = purego.Dlopen("libEGL.so.1", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	}
	if err != nil {
		libEGL, err = purego.Dlopen("libEGL.so.1.0.0", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	}

	libGLES, err = purego.Dlopen("libGLESv2.so", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		libGLES, err = purego.Dlopen("libGLESv2.so.2.0.0", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	}
	if err != nil {
		libGLES, err = purego.Dlopen("libGLESv3.so", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	}

	// On desktop Linux, SDL_GL_GetProcAddress will be used for GL functions
	// libGL is loaded separately for GLES support on desktop
	libGL, err = purego.Dlopen("libGL.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		libGL = 0
	}

	// Load EGL functions only if available
	if libEGL != 0 {
		purego.RegisterLibFunc(&eglGetDisplay, libEGL, "eglGetDisplay")
		purego.RegisterLibFunc(&eglInitialize, libEGL, "eglInitialize")
		purego.RegisterLibFunc(&eglQueryString, libEGL, "eglQueryString")
		purego.RegisterLibFunc(&eglChooseConfig, libEGL, "eglChooseConfig")
		purego.RegisterLibFunc(&eglGetConfigAttrib, libEGL, "eglGetConfigAttrib")
		purego.RegisterLibFunc(&eglCreateWindowSurface, libEGL, "eglCreateWindowSurface")
		purego.RegisterLibFunc(&eglDestroySurface, libEGL, "eglDestroySurface")
		purego.RegisterLibFunc(&eglCreateContext, libEGL, "eglCreateContext")
		purego.RegisterLibFunc(&eglDestroyContext, libEGL, "eglDestroyContext")
		purego.RegisterLibFunc(&eglMakeCurrent, libEGL, "eglMakeCurrent")
		purego.RegisterLibFunc(&eglSwapBuffers, libEGL, "eglSwapBuffers")
		purego.RegisterLibFunc(&eglTerminate, libEGL, "eglTerminate")
		purego.RegisterLibFunc(&eglGetError, libEGL, "eglGetError")
		purego.RegisterLibFunc(&eglQuerySurface, libEGL, "eglQuerySurface")
		purego.RegisterLibFunc(&eglGetProcAddress, libEGL, "eglGetProcAddress")
		purego.RegisterLibFunc(&eglBindAPI, libEGL, "eglBindAPI")
	}

	// Load GLES functions only if available (for Android/mobile)
	if libGLES != 0 {
		purego.RegisterLibFunc(&glActiveTexture, libGLES, "glActiveTexture")
		purego.RegisterLibFunc(&glAttachShader, libGLES, "glAttachShader")
		purego.RegisterLibFunc(&glBindBuffer, libGLES, "glBindBuffer")
		purego.RegisterLibFunc(&glBindFramebuffer, libGLES, "glBindFramebuffer")
		purego.RegisterLibFunc(&glBindTexture, libGLES, "glBindTexture")
		purego.RegisterLibFunc(&glBlendFunc, libGLES, "glBlendFunc")
		purego.RegisterLibFunc(&glBlendFuncSeparate, libGLES, "glBlendFuncSeparate")
		purego.RegisterLibFunc(&glClear, libGLES, "glClear")
		purego.RegisterLibFunc(&glClearColor, libGLES, "glClearColor")
		purego.RegisterLibFunc(&glCreateProgram, libGLES, "glCreateProgram")
		purego.RegisterLibFunc(&glCreateShader, libGLES, "glCreateShader")
		purego.RegisterLibFunc(&glDrawArrays, libGLES, "glDrawArrays")
		purego.RegisterLibFunc(&glDrawElements, libGLES, "glDrawElements")
		purego.RegisterLibFunc(&glDepthFunc, libGLES, "glDepthFunc")
		purego.RegisterLibFunc(&glDepthMask, libGLES, "glDepthMask")
		purego.RegisterLibFunc(&glEnable, libGLES, "glEnable")
		purego.RegisterLibFunc(&glDisable, libGLES, "glDisable")
		purego.RegisterLibFunc(&glEnableVertexAttribArray, libGLES, "glEnableVertexAttribArray")
		purego.RegisterLibFunc(&glDisableVertexAttribArray, libGLES, "glDisableVertexAttribArray")
		purego.RegisterLibFunc(&glGenBuffers, libGLES, "glGenBuffers")
		purego.RegisterLibFunc(&glGenFramebuffers, libGLES, "glGenFramebuffers")
		purego.RegisterLibFunc(&glGenTextures, libGLES, "glGenTextures")
		purego.RegisterLibFunc(&glGetError, libGLES, "glGetError")
		purego.RegisterLibFunc(&glGetString, libGLES, "glGetString")
		purego.RegisterLibFunc(&glLinkProgram, libGLES, "glLinkProgram")
		purego.RegisterLibFunc(&glShaderSource, libGLES, "glShaderSource")
		purego.RegisterLibFunc(&glTexImage2D, libGLES, "glTexImage2D")
		purego.RegisterLibFunc(&glTexParameteri, libGLES, "glTexParameteri")
		purego.RegisterLibFunc(&glFramebufferTexture2D, libGLES, "glFramebufferTexture2D")
		purego.RegisterLibFunc(&glCheckFramebufferStatus, libGLES, "glCheckFramebufferStatus")
		// GPU timer queries are desktop-only (not in GLES 2.0 core)
		purego.RegisterLibFunc(&glUniform1i, libGLES, "glUniform1i")
		purego.RegisterLibFunc(&glUniform2f, libGLES, "glUniform2f")
		purego.RegisterLibFunc(&glUniform3f, libGLES, "glUniform3f")
		purego.RegisterLibFunc(&glUniform4f, libGLES, "glUniform4f")
		purego.RegisterLibFunc(&glUseProgram, libGLES, "glUseProgram")
		purego.RegisterLibFunc(&glViewport, libGLES, "glViewport")
		purego.RegisterLibFunc(&glVertexAttribPointer, libGLES, "glVertexAttribPointer")
		purego.RegisterLibFunc(&glDeleteBuffers, libGLES, "glDeleteBuffers")
		purego.RegisterLibFunc(&glDeleteFramebuffers, libGLES, "glDeleteFramebuffers")
		purego.RegisterLibFunc(&glDeleteProgram, libGLES, "glDeleteProgram")
		purego.RegisterLibFunc(&glGetProgramInfoLog, libGLES, "glGetProgramInfoLog")
		purego.RegisterLibFunc(&glDeleteShader, libGLES, "glDeleteShader")
		purego.RegisterLibFunc(&glDeleteTextures, libGLES, "glDeleteTextures")
		purego.RegisterLibFunc(&glCompileShader, libGLES, "glCompileShader")
		purego.RegisterLibFunc(&glGetUniformLocation, libGLES, "glGetUniformLocation")
		purego.RegisterLibFunc(&glGetAttribLocation, libGLES, "glGetAttribLocation")
		purego.RegisterLibFunc(&glGetShaderiv, libGLES, "glGetShaderiv")
		purego.RegisterLibFunc(&glGetProgramiv, libGLES, "glGetProgramiv")
		purego.RegisterLibFunc(&glScissor, libGLES, "glScissor")
		purego.RegisterLibFunc(&glReadPixels, libGLES, "glReadPixels")
	}

	return nil
}
