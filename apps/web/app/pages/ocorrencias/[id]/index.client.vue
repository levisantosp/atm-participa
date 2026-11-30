<script setup lang="ts">
import {
  CalendarDaysIcon,
  CheckCircle2Icon,
  CircleDotIcon,
  CircleXIcon,
  Clock3Icon,
  EllipsisVertical,
  MapPinIcon,
  Share,
  SquareExclamationPoint,
  ThumbsUp
} from '@lucide/vue'
import {
  getIssuesByIdQueryKey,
  type Issue,
  useGetIssuesById,
  useGetUsersByUserIdUpvotes,
  usePostIssuesByIdUpvote
} from 'api-client'
import dayjs from 'dayjs'
import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Menubar,
  MenubarContent,
  MenubarItem,
  MenubarMenu,
  MenubarTrigger,
  Spinner
} from 'ui'
import { toast } from 'vue-sonner'
import ReportDialog from '~/components/report-dialog.vue'
import { auth } from '~/lib/auth'
import { queryClient } from '~/lib/query-client'

definePageMeta({
  layout: 'default'
})

const route = useRoute('ocorrencias-id')
const reportIssueId = ref<Issue['id'] | null>(null)
const router = useRouter()
const config = useRuntimeConfig()
const session = auth.useSession()

const {
  data: issue,
  isPending,
  error
} = useGetIssuesById({
  path: computed(() => ({
    id: BigInt(route.params.id)
  }))
})

watch(error, (err) => {
  if (err?.status === 404) {
    toast.error('Ocorrência não encontrada')
    router.back()
  }
})

const { data: upvotesData, isFetching: isFetchingUpvotes } =
  useGetUsersByUserIdUpvotes(
    {
      path: computed(() => ({
        userId: BigInt(session.data.value?.userId ?? 0)
      })),
      query: computed(() => ({
        issuesIds: issue.value ? [BigInt(issue.value.id)] : [],
        limit: 100n
      }))
    },
    {
      query: {
        enabled: computed(
          () =>
            Boolean(issue.value) &&
            !session.isPending.value &&
            Boolean(session.data.value?.userId)
        )
      }
    }
  )

const localVotes = ref(new Set<string>())

watch(
  upvotesData,
  (data) => {
    localVotes.value = new Set(
      data?.items?.map((upvote) => upvote.issueId) ?? []
    )
  },
  {
    immediate: true
  }
)

const { isPending: isUpvoting, mutate } = usePostIssuesByIdUpvote({
  mutation: {
    onSuccess(data) {
      if (localVotes.value.has(data.id)) {
        localVotes.value.delete(data.id)
      } else {
        localVotes.value.add(data.id)
      }

      queryClient.setQueryData<Issue>(
        getIssuesByIdQueryKey({
          path: {
            id: BigInt(data.id)
          }
        }),
        (current) =>
          current && {
            ...current,
            upvotes: data.upvotes
          }
      )
    }
  }
})

const statusInfo = computed(() => {
  const statuses: Record<
    string,
    {
      label: string
      icon: typeof CircleDotIcon
      class: string
    }
  > = {
    open: {
      label: 'Aberta',
      icon: CircleDotIcon,
      class: 'bg-sky-500/10 text-sky-700 dark:text-sky-300 ring-sky-400/20'
    },
    in_review: {
      label: 'Em análise',
      icon: Clock3Icon,
      class:
        'bg-amber-500/10 text-amber-700 dark:text-amber-300 ring-amber-400/20'
    },
    closed: {
      label: 'Reprovada',
      icon: CircleXIcon,
      class: 'bg-red-500/10 text-red-700 dark:text-red-300 ring-red-400/20'
    },
    completed: {
      label: 'Aprovada',
      icon: CheckCircle2Icon,
      class:
        'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 ring-emerald-400/20'
    }
  }
  return issue.value
    ? (statuses[issue.value.status] ?? {
        label: issue.value.status,
        icon: CircleDotIcon,
        class: 'bg-muted text-muted-foreground ring-border'
      })
    : null
})

function upvote() {
  if (issue.value && !isUpvoting.value) {
    mutate({
      path: {
        id: BigInt(issue.value.id)
      }
    })
  }
}
async function copy(id: string) {
  await navigator.clipboard.writeText(
    `${window.location.origin}/ocorrencias/${id}`
  )
  toast.success('Link copiado para área de transferência')
}
</script>

<template>
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-5 px-4 pb-12">
    <header>
      <h1 class="text-xl font-bold tracking-tight sm:text-2xl">
        Detalhes da ocorrência
      </h1>
    </header>

    <div v-if="isPending" class="flex justify-center py-16">
      <Spinner />
    </div>

    <Card v-else-if="issue" class="w-full">
      <CardHeader>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <NuxtLink
            v-if="issue.author"
            :href="`/${issue.author.username}`"
            class="flex flex-wrap gap-1 hover:text-blue-400 transition duration-200"
          >
            <span>{{ issue.author.displayName }}</span>
            <span class="text-muted-foreground"
              >@{{ issue.author.username }}</span
            >
          </NuxtLink>
          <div class="ml-auto flex items-center gap-2">
            <span
              v-if="statusInfo"
              class="inline-flex items-center gap-1 rounded-full px-2.5 py-1 text-xs font-medium ring-1 ring-inset"
              :class="statusInfo.class"
            >
              <component :is="statusInfo.icon" :size="13" />
              {{ statusInfo.label }}
            </span>
            <Menubar class="border-none">
              <MenubarMenu>
                <MenubarTrigger
                  aria-label="Ações da ocorrência"
                  class="cursor-pointer"
                >
                  <EllipsisVertical />
                </MenubarTrigger>

                <MenubarContent>
                  <MenubarItem class="cursor-pointer" @select="copy(issue.id)">
                    <Share />
                    Copiar link
                  </MenubarItem>

                  <MenubarItem
                    class="cursor-pointer text-destructive hover:bg-destructive!"
                    @select="reportIssueId = issue.id"
                  >
                    <SquareExclamationPoint />
                    Reportar
                  </MenubarItem>
                </MenubarContent>
              </MenubarMenu>
            </Menubar>
          </div>
        </div>
        <CardTitle>{{ issue.title }}</CardTitle>
        <CardDescription class="whitespace-pre-wrap">{{
          issue.description
        }}</CardDescription>
      </CardHeader>

      <CardContent class="flex flex-col gap-4">
        <div
          v-if="issue.images?.length"
          class="grid gap-3"
          :class="{ 'sm:grid-cols-2': issue.images.length > 1 }"
        >
          <NuxtImg
            v-for="(image, index) in issue.images"
            :key="image"
            :src="`${config.public.cdnUrl}/issues/${issue.id}/${image}`"
            :alt="`Foto ${index + 1} da ocorrência: ${issue.title}`"
            class="aspect-video w-full rounded-xl object-cover"
          />
        </div>
        <div class="flex items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-3">
            <time
              :datetime="issue.createdAt"
              class="inline-flex items-center gap-1.5 text-xs text-muted-foreground"
            >
              <CalendarDaysIcon :size="14" />
              {{ dayjs(issue.createdAt).format('DD/MM/YYYY [às] HH:mm') }}
            </time>
            <span
              class="inline-flex items-center gap-1.5 text-xs text-muted-foreground"
            >
              <MapPinIcon :size="14" />
              Bairro {{ issue.neighborhood }}
            </span>
          </div>
          <Button
            variant="ghost"
            :disabled="isFetchingUpvotes || isUpvoting"
            :aria-pressed="localVotes.has(issue.id)"
            :aria-label="`Apoiar ocorrência, total de apoios: ${issue.upvotes}`"
            @click="upvote"
          >
            <Spinner v-if="isFetchingUpvotes || isUpvoting" />
            <span v-else class="flex items-center gap-1">
              <ThumbsUp :class="{ 'fill-current': localVotes.has(issue.id) }" />
              {{ issue.upvotes }}
            </span>
          </Button>
        </div>
      </CardContent>
    </Card>

    <ReportDialog v-model:issue-id="reportIssueId" />
  </div>
</template>
