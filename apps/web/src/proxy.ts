import { clerkMiddleware } from "@clerk/nextjs/server";

// Fast path for page navigation: signed-out visitors to /dashboard go straight
// to sign-in instead of seeing the app shell first. This is UX only. The real
// checks sit next to the data (apiGet in lib/api.ts calls auth.protect()), and
// the Go API verifies the token on every call, as Clerk v7 recommends.
export default clerkMiddleware(async (auth, req) => {
  const path = req.nextUrl.pathname;
  if (path === "/dashboard" || path.startsWith("/dashboard/")) {
    await auth.protect();
  }
});

export const config = {
  matcher: [
    // Skip Next internals and static files.
    "/((?!_next|[^?]*\\.(?:html?|css|js(?!on)|jpe?g|webp|png|gif|svg|ttf|woff2?|ico|csv|docx?|xlsx?|zip|webmanifest)).*)",
    "/(api|trpc)(.*)",
  ],
};
